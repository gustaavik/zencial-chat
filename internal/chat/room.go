package chat

import (
	"encoding/json"
	"log"
	"sync"
	"time"
	"zencial-chat/internal/models"
)

// Room represents a chat room
type Room struct {
	ID         string
	Name       string
	Password   string // Store password for room validation but not for encryption
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

// NewRoom creates a new chat room
func NewRoom(id, name, password string) *Room {
	room := &Room{
		ID:         id,
		Name:       name,
		Password:   password, // Password stored for access control, not encryption
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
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
			clientCount := len(r.Clients)
			r.mu.Unlock()

			log.Printf("Client %s registered to room %s (total clients: %d)", client.Username, r.ID, clientCount)

			// Notify other clients about new user (system messages are not encrypted)
			joinMsg := models.Message{
				Type:      "user_joined",
				Content:   "",
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
				Encrypted: false,
			}

			r.broadcastToOthers(joinMsg, client)

		case client := <-r.Unregister:
			r.mu.Lock()
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				close(client.Send)
				clientCount := len(r.Clients)
				r.mu.Unlock()

				log.Printf("Client %s unregistered from room %s (remaining clients: %d)", client.Username, r.ID, clientCount)

				// Notify other clients about user leaving (system messages are not encrypted)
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
			log.Printf("Broadcasting message in room %s to %d clients", r.ID, len(r.Clients))
			log.Printf("Broadcasting message: %s", string(message))

			r.mu.RLock()
			clientsSent := 0
			for client := range r.Clients {
				select {
				case client.Send <- message:
					clientsSent++
				default:
					log.Printf("Failed to send to client %s - closing connection", client.Username)
					close(client.Send)
					delete(r.Clients, client)
				}
			}
			r.mu.RUnlock()

			log.Printf("Message broadcasted to %d clients in room %s", clientsSent, r.ID)
		}
	}
}

// broadcastToOthers sends a message to all clients except the sender
func (r *Room) broadcastToOthers(msg models.Message, sender *Client) {
	msgBytes, _ := json.Marshal(msg)
	r.mu.RLock()
	defer r.mu.RUnlock()

	log.Printf("Broadcasting %s message in room %s: %s", msg.Type, r.ID, msg.Username)
	log.Printf("Message content: %s", msg.Content)

	sentCount := 0
	for client := range r.Clients {
		if client != sender {
			select {
			case client.Send <- msgBytes:
				sentCount++
			default:
				log.Printf("Failed to send %s message to client %s", msg.Type, client.Username)
				close(client.Send)
				delete(r.Clients, client)
			}
		}
	}

	log.Printf("Sent %s message to %d other clients", msg.Type, sentCount)
}
