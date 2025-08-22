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
		Broadcast:     make(chan []byte),
		Register:      make(chan *Client),
		Unregister:    make(chan *Client),
		EncryptionKey: key,
	}

	go room.Run()
	return room
}

// Run starts the room's message handling loop
func (r *Room) Run() {
	for {
		select {
		case client := <-r.Register:
			r.mu.Lock()
			r.Clients[client] = true
			r.mu.Unlock()

			// Notify other clients about new user
			joinMsg := models.Message{
				Type:      "user_joined",
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
			}

			r.broadcastToOthers(joinMsg, client)

		case client := <-r.Unregister:
			r.mu.Lock()
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				close(client.Send)
			}
			r.mu.Unlock()

			// Notify other clients about user leaving
			leaveMsg := models.Message{
				Type:      "user_left",
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
			}
			r.broadcastToOthers(leaveMsg, nil)

		case message := <-r.Broadcast:
			r.mu.RLock()
			for client := range r.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(r.Clients, client)
				}
			}
			r.mu.RUnlock()
		}
	}
}

// broadcastToOthers sends a message to all clients except the sender
func (r *Room) broadcastToOthers(msg models.Message, sender *Client) {
	msgBytes, _ := json.Marshal(msg)
	r.mu.RLock()
	defer r.mu.RUnlock()

	// log type, content and id
	log.Printf("Broadcasting message to room %s: %s (%s)", r.ID, msg.Content, msg.Type)

	for client := range r.Clients {
		if client != sender {
			select {
			case client.Send <- msgBytes:
			default:
				close(client.Send)
				delete(r.Clients, client)
			}
		}
	}
}
