package chat

import "sync"

// Hub manages all chat rooms
type Hub struct {
	Rooms map[string]*Room
	mu    sync.RWMutex
}

// NewHub creates a new chat hub
func NewHub() *Hub {
	return &Hub{
		Rooms: make(map[string]*Room),
	}
}

// Run starts the hub (placeholder for future hub-level operations)
func (h *Hub) Run() {
	// Hub-level operations can be added here
	// For now, individual rooms handle their own operations
}

// GetOrCreateRoom gets an existing room or creates a new one
func (h *Hub) GetOrCreateRoom(roomID, roomName, password string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.Rooms[roomID]; exists {
		return room
	}

	room := NewRoom(roomID, roomName, password)
	h.Rooms[roomID] = room
	return room
}

// RemoveRoom removes a room if it's empty
func (h *Hub) RemoveRoom(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.Rooms[roomID]; exists {
		room.mu.RLock()
		clientCount := len(room.Clients)
		room.mu.RUnlock()

		if clientCount == 0 {
			delete(h.Rooms, roomID)
		}
	}
}
