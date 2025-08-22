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
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

// NewRoom creates a new chat room
func NewRoom(id, name string) *Room {
	room := &Room{
		ID:         id,
		Name:       name,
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

			// Send current users' public keys to the new client
			r.sendUserListToClient(client)

			// Notify other clients about new user and share public key
			joinMsg := models.Message{
				Type:      "user_joined",
				Content:   "",
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
				Encrypted: false,
			}
			r.broadcastToOthers(joinMsg, client)

			// Send public key exchange message
			keyMsg := models.KeyExchangeMessage{
				Type:      "key_exchange",
				Username:  client.Username,
				PublicKey: client.PublicKey,
				RoomID:    r.ID,
			}
			keyMsgBytes, _ := json.Marshal(keyMsg)
			r.broadcastToOthers(models.Message{
				Type:      "key_exchange",
				Content:   string(keyMsgBytes),
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
				Encrypted: false,
			}, client)

		case client := <-r.Unregister:
			r.mu.Lock()
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				close(client.Send)
				clientCount := len(r.Clients)
				r.mu.Unlock()

				log.Printf("Client %s unregistered from room %s (remaining clients: %d)", client.Username, r.ID, clientCount)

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
			log.Printf("Broadcasting message in room %s to %d clients", r.ID, len(r.Clients))

			r.mu.RLock()
			for client := range r.Clients {
				select {
				case client.Send <- message:
					log.Printf("Message sent to client %s", client.Username)
				default:
					log.Printf("Failed to send to client %s - closing connection", client.Username)
					close(client.Send)
					delete(r.Clients, client)
				}
			}
			r.mu.RUnlock()
		}
	}
}

// sendUserListToClient sends the list of current users and their public keys to a newly connected client
func (r *Room) sendUserListToClient(newClient *Client) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for client := range r.Clients {
		if client != newClient {
			keyMsg := models.KeyExchangeMessage{
				Type:      "key_exchange",
				Username:  client.Username,
				PublicKey: client.PublicKey,
				RoomID:    r.ID,
			}
			keyMsgBytes, _ := json.Marshal(keyMsg)

			msg := models.Message{
				Type:      "key_exchange",
				Content:   string(keyMsgBytes),
				Username:  client.Username,
				RoomID:    r.ID,
				Timestamp: time.Now(),
				Encrypted: false,
			}

			msgBytes, _ := json.Marshal(msg)
			select {
			case newClient.Send <- msgBytes:
				log.Printf("Sent key exchange for %s to new client %s", client.Username, newClient.Username)
			default:
				log.Printf("Failed to send key exchange to new client %s", newClient.Username)
			}
		}
	}
}

// broadcastToOthers sends a message to all clients except the sender
func (r *Room) broadcastToOthers(msg models.Message, sender *Client) {
	msgBytes, _ := json.Marshal(msg)
	r.mu.RLock()
	defer r.mu.RUnlock()

	log.Printf("Broadcasting %s message in room %s", msg.Type, r.ID)

	for client := range r.Clients {
		if client != sender {
			select {
			case client.Send <- msgBytes:
				log.Printf("Sent %s message to client %s", msg.Type, client.Username)
			default:
				log.Printf("Failed to send %s message to client %s", msg.Type, client.Username)
				close(client.Send)
				delete(r.Clients, client)
			}
		}
	}
}
