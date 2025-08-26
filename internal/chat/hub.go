package chat

import (
	"log"
	"sync"
	"time"
)

// Hub manages all chat rooms
type Hub struct {
	Rooms        map[string]*Room
	mu           sync.RWMutex
	roomCleanup  chan string
	shutdownChan chan struct{}
}

// NewHub creates a new chat hub
func NewHub() *Hub {
	return &Hub{
		Rooms:        make(map[string]*Room),
		roomCleanup:  make(chan string, 100),
		shutdownChan: make(chan struct{}),
	}
}

// Run starts the hub's management operations
func (h *Hub) Run() {
	// Start room cleanup goroutine
	go h.runRoomCleanup()

	log.Println("🚀 Chat Hub started - managing rooms and encryption sessions")
}

// runRoomCleanup handles automatic cleanup of empty rooms
func (h *Hub) runRoomCleanup() {
	// Cleanup timer - check for empty rooms every 5 minutes
	cleanupTicker := time.NewTicker(5 * time.Minute)
	defer cleanupTicker.Stop()

	// Immediate cleanup channel for when users disconnect
	for {
		select {
		case roomID := <-h.roomCleanup:
			h.cleanupRoomIfEmpty(roomID)

		case <-cleanupTicker.C:
			h.cleanupEmptyRooms()

		case <-h.shutdownChan:
			log.Println("🛑 Hub cleanup goroutine shutting down")
			return
		}
	}
}

// GetOrCreateRoom gets an existing room or creates a new one
func (h *Hub) GetOrCreateRoom(roomID, roomName, password string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.Rooms[roomID]; exists {
		log.Printf("📂 Returning existing room: %s (%d clients)", roomID, room.GetClientCount())
		return room
	}

	room := NewRoom(roomID, roomName, password)
	h.Rooms[roomID] = room

	log.Printf("🆕 Created new room: %s (%s) with E2E encryption", roomID, roomName)
	return room
}

// RemoveRoom removes a room if it's empty
func (h *Hub) RemoveRoom(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.Rooms[roomID]; exists {
		clientCount := room.GetClientCount()
		if clientCount == 0 {
			delete(h.Rooms, roomID)
			log.Printf("🗑️  Removed empty room: %s", roomID)
		} else {
			log.Printf("⚠️  Cannot remove room %s - still has %d clients", roomID, clientCount)
		}
	}
}

// RequestRoomCleanup queues a room for cleanup check
func (h *Hub) RequestRoomCleanup(roomID string) {
	select {
	case h.roomCleanup <- roomID:
		// Queued successfully
	default:
		// Cleanup queue full, skip this request
		log.Printf("⚠️  Cleanup queue full, skipping cleanup request for room: %s", roomID)
	}
}

// cleanupRoomIfEmpty removes a specific room if it's empty
func (h *Hub) cleanupRoomIfEmpty(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.Rooms[roomID]; exists {
		clientCount := room.GetClientCount()
		if clientCount == 0 {
			delete(h.Rooms, roomID)
			log.Printf("🧹 Auto-cleaned empty room: %s", roomID)
		}
	}
}

// cleanupEmptyRooms performs periodic cleanup of all empty rooms
func (h *Hub) cleanupEmptyRooms() {
	h.mu.Lock()
	defer h.mu.Unlock()

	var emptyRooms []string

	for roomID, room := range h.Rooms {
		if room.GetClientCount() == 0 {
			emptyRooms = append(emptyRooms, roomID)
		}
	}

	for _, roomID := range emptyRooms {
		delete(h.Rooms, roomID)
	}

	if len(emptyRooms) > 0 {
		log.Printf("🧹 Periodic cleanup removed %d empty rooms: %v", len(emptyRooms), emptyRooms)
	}
}

// GetRoomCount returns the number of active rooms
func (h *Hub) GetRoomCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.Rooms)
}

// GetTotalClientCount returns the total number of connected clients across all rooms
func (h *Hub) GetTotalClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	totalClients := 0
	for _, room := range h.Rooms {
		totalClients += room.GetClientCount()
	}
	return totalClients
}

// GetRoomInfo returns information about a specific room
func (h *Hub) GetRoomInfo(roomID string) map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if room, exists := h.Rooms[roomID]; exists {
		return room.GetRoomInfo()
	}
	return nil
}

// GetAllRoomsInfo returns information about all rooms
func (h *Hub) GetAllRoomsInfo() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	roomsInfo := make(map[string]interface{})

	for roomID, room := range h.Rooms {
		roomsInfo[roomID] = room.GetRoomInfo()
	}

	return map[string]interface{}{
		"totalRooms":   len(h.Rooms),
		"totalClients": h.getTotalClientCountUnsafe(),
		"rooms":        roomsInfo,
	}
}

// getTotalClientCountUnsafe returns total clients without locking (internal use)
func (h *Hub) getTotalClientCountUnsafe() int {
	totalClients := 0
	for _, room := range h.Rooms {
		totalClients += room.GetClientCount()
	}
	return totalClients
}

// GetHubStats returns hub statistics for monitoring
func (h *Hub) GetHubStats() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	roomStats := make(map[string]int)
	totalClients := 0

	for roomID, room := range h.Rooms {
		clientCount := room.GetClientCount()
		roomStats[roomID] = clientCount
		totalClients += clientCount
	}

	return map[string]interface{}{
		"timestamp":         time.Now().Unix(),
		"totalRooms":        len(h.Rooms),
		"totalClients":      totalClients,
		"roomClientCounts":  roomStats,
		"encryptionEnabled": true,
		"protocol":          "Signal-like E2E",
	}
}

// BroadcastToAllRooms sends a system message to all rooms (admin use)
func (h *Hub) BroadcastToAllRooms(message interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	log.Printf("📢 Broadcasting system message to %d rooms", len(h.Rooms))

	for roomID, room := range h.Rooms {
		select {
		case room.Broadcast <- []byte(message.(string)):
			log.Printf("✅ Broadcast sent to room: %s", roomID)
		default:
			log.Printf("❌ Failed to broadcast to room: %s", roomID)
		}
	}
}

// Shutdown gracefully shuts down the hub
func (h *Hub) Shutdown() {
	log.Println("🛑 Shutting down Chat Hub...")

	// Signal cleanup goroutine to stop
	close(h.shutdownChan)

	h.mu.Lock()
	defer h.mu.Unlock()

	// Log final stats
	totalClients := h.getTotalClientCountUnsafe()
	log.Printf("📊 Final hub stats: %d rooms, %d clients", len(h.Rooms), totalClients)

	// Clear rooms map
	h.Rooms = make(map[string]*Room)

	log.Println("✅ Chat Hub shutdown complete")
}

// IsRoomActive checks if a room exists and has active clients
func (h *Hub) IsRoomActive(roomID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if room, exists := h.Rooms[roomID]; exists {
		return room.GetClientCount() > 0
	}
	return false
}

// GetActiveRoomIDs returns a list of room IDs that have active clients
func (h *Hub) GetActiveRoomIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var activeRooms []string
	for roomID, room := range h.Rooms {
		if room.GetClientCount() > 0 {
			activeRooms = append(activeRooms, roomID)
		}
	}
	return activeRooms
}
