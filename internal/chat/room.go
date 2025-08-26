package chat

import (
	"encoding/json"
	"log"
	"sync"
	"time"
	"zencial-chat/internal/encryption"
	"zencial-chat/internal/models"
)

// Room represents a chat room
type Room struct {
	ID            string
	Name          string
	Clients       map[*Client]bool
	ClientsByName map[string]*Client // Username -> Client mapping
	Broadcast     chan []byte
	Register      chan *Client
	Unregister    chan *Client
	mu            sync.RWMutex
	EncryptionKey []byte
}

// NewRoom creates a new chat room
func NewRoom(id, name, password string) *Room {
	em := encryption.NewManager()
	salt, _ := em.GenerateSalt()
	key := em.DeriveKey(password, salt)

	room := &Room{
		ID:            id,
		Name:          name,
		Clients:       make(map[*Client]bool),
		ClientsByName: make(map[string]*Client),
		Broadcast:     make(chan []byte),
		Register:      make(chan *Client),
		Unregister:    make(chan *Client),
		EncryptionKey: key,
	}

	go room.Run()
	return room
}

// GetClientByUsername finds a client by username
func (r *Room) GetClientByUsername(username string) *Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.ClientsByName[username]
}

// GetConnectedUsernames returns list of connected usernames
func (r *Room) GetConnectedUsernames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	usernames := make([]string, 0, len(r.ClientsByName))
	for username := range r.ClientsByName {
		usernames = append(usernames, username)
	}
	return usernames
}

// GetClientCount returns the number of connected clients
func (r *Room) GetClientCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Clients)
}

// Run starts the room's message handling loop
func (r *Room) Run() {
	for {
		select {
		case client := <-r.Register:
			r.mu.Lock()
			r.Clients[client] = true
			r.ClientsByName[client.Username] = client
			clientCount := len(r.Clients)
			r.mu.Unlock()

			log.Printf("✅ Client %s registered to room %s (total clients: %d)",
				client.Username, r.ID, clientCount)

			// Send a simple connection confirmation first
			confirmMsg := models.Message{
				Type:      "connection_confirmed",
				Content:   "Welcome to the room",
				Username:  "SYSTEM",
				RoomID:    r.ID,
				Timestamp: time.Now(),
				Encrypted: false,
			}

			// Send directly to the new client
			if msgBytes, err := json.Marshal(confirmMsg); err == nil {
				select {
				case client.Send <- msgBytes:
					log.Printf("✅ Sent connection confirmation to %s", client.Username)
				default:
					log.Printf("❌ Failed to send connection confirmation to %s", client.Username)
				}
			}

			// Notify other clients about new user (not the client themselves)
			if clientCount > 1 { // Only if there are other clients
				joinMsg := models.Message{
					Type:      "user_joined",
					Content:   "",
					Username:  client.Username,
					RoomID:    r.ID,
					Timestamp: time.Now(),
					Encrypted: false,
				}

				r.broadcastToOthers(joinMsg, client)

				// If client has public key bundle, send separate key exchange message
				if keyBundle := client.GetPublicKeyBundle(); keyBundle != nil {
					keyExchangeMsg := models.KeyExchangeMessage{
						Type:                  "public_key_bundle",
						Username:              client.Username,
						RoomID:                r.ID,
						Timestamp:             time.Now(),
						SenderPublicKeyBundle: keyBundle,
					}

					r.broadcastToOthers(keyExchangeMsg, client)
					log.Printf("📤 Sent public key bundle for %s to other clients", client.Username)
				}
			} else {
				log.Printf("ℹ️  Client %s is alone in room %s", client.Username, r.ID)
			}

		case client := <-r.Unregister:
			r.mu.Lock()
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				delete(r.ClientsByName, client.Username)
				close(client.Send)
				clientCount := len(r.Clients)
				r.mu.Unlock()

				log.Printf("Client %s unregistered from room %s (remaining clients: %d)",
					client.Username, r.ID, clientCount)

				// Notify other clients about user leaving
				leaveMsg := models.Message{
					Type:      "user_left",
					Content:   "",
					Username:  client.Username,
					RoomID:    r.ID,
					Timestamp: time.Now(),
					Encrypted: false,
				}
				r.broadcastToOthers(leaveMsg, nil)
			} else {
				r.mu.Unlock()
			}

		case message := <-r.Broadcast:
			r.mu.RLock()
			clientCount := len(r.Clients)
			log.Printf("Broadcasting message in room %s to %d clients", r.ID, clientCount)

			for client := range r.Clients {
				select {
				case client.Send <- message:
					log.Printf("Message sent to client %s", client.Username)
				default:
					log.Printf("Failed to send to client %s - closing connection", client.Username)
					close(client.Send)
					delete(r.Clients, client)
					delete(r.ClientsByName, client.Username)
				}
			}
			r.mu.RUnlock()
		}
	}
}

// broadcastToOthers sends a message to all clients except the sender
func (r *Room) broadcastToOthers(msg interface{}, sender *Client) {
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Extract message type for logging
	var msgType string
	if m, ok := msg.(models.Message); ok {
		msgType = m.Type
	} else if m, ok := msg.(struct {
		models.Message
		PublicKeyBundle *models.PublicKeyBundle `json:"publicKeyBundle,omitempty"`
	}); ok {
		msgType = m.Type + "_with_keys"
	} else {
		msgType = "unknown"
	}

	log.Printf("Broadcasting %s message in room %s to %d clients",
		msgType, r.ID, len(r.Clients))

	successCount := 0
	for client := range r.Clients {
		if client != sender {
			select {
			case client.Send <- msgBytes:
				log.Printf("Sent %s message to client %s", msgType, client.Username)
				successCount++
			default:
				log.Printf("Failed to send %s message to client %s", msgType, client.Username)
				close(client.Send)
				delete(r.Clients, client)
				delete(r.ClientsByName, client.Username)
			}
		}
	}

	log.Printf("Successfully broadcast %s message to %d/%d clients",
		msgType, successCount, len(r.Clients))
}

// SendToSpecificClient sends a message to a specific client
func (r *Room) SendToSpecificClient(username string, message interface{}) bool {
	r.mu.RLock()
	client, exists := r.ClientsByName[username]
	r.mu.RUnlock()

	if !exists {
		log.Printf("Client %s not found in room %s", username, r.ID)
		return false
	}

	msgBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message for %s: %v", username, err)
		return false
	}

	select {
	case client.Send <- msgBytes:
		log.Printf("Sent message to specific client %s", username)
		return true
	default:
		log.Printf("Failed to send message to specific client %s", username)
		r.mu.Lock()
		close(client.Send)
		delete(r.Clients, client)
		delete(r.ClientsByName, username)
		r.mu.Unlock()
		return false
	}
}

// GetRoomInfo returns information about the room
func (r *Room) GetRoomInfo() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	usernames := make([]string, 0, len(r.ClientsByName))
	for username := range r.ClientsByName {
		usernames = append(usernames, username)
	}

	return map[string]interface{}{
		"id":          r.ID,
		"name":        r.Name,
		"clientCount": len(r.Clients),
		"users":       usernames,
	}
}
