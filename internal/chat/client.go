package chat

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
	"zencial-chat/internal/encryption"
	"zencial-chat/internal/models"

	"github.com/gorilla/websocket"
)

// Client represents a connected user
type Client struct {
	ID       string
	Username string
	Conn     *websocket.Conn
	Room     *Room
	Send     chan []byte
	mu       sync.RWMutex
}

// NewClient creates a new client
func NewClient(username string, conn *websocket.Conn) *Client {
	return &Client{
		ID:       generateClientID(),
		Username: username,
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}
}

// generateClientID generates a unique client ID
func generateClientID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// ReadPump handles reading messages from the WebSocket
func (c *Client) ReadPump() {
	defer func() {
		log.Printf("ReadPump exiting for client %s (%s)", c.Username, c.ID)
		c.Room.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		log.Printf("Pong received from client %s", c.Username)
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	em := encryption.NewManager()
	log.Printf("ReadPump started for client %s (%s)", c.Username, c.ID)

	for {
		var msg models.Message
		log.Printf("Waiting for message from client %s...", c.Username)

		if err := c.Conn.ReadJSON(&msg); err != nil {
			log.Printf("ReadJSON error for client %s: %v", c.Username, err)
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Unexpected WebSocket close error for %s: %v", c.Username, err)
			} else {
				log.Printf("Expected WebSocket close for %s: %v", c.Username, err)
			}
			break
		}

		log.Printf("Received raw message from %s: Type=%s, Content=%s, Encrypted=%v",
			c.Username, msg.Type, msg.Content, msg.Encrypted)

		// Decrypt message if it's encrypted
		if msg.Encrypted && msg.Type == "message" {
			log.Printf("Decrypting message from %s", c.Username)
			decryptedContent, err := em.Decrypt(msg.Content, c.Room.EncryptionKey)
			if err != nil {
				log.Printf("Decryption error for %s: %v", c.Username, err)
				continue
			}
			msg.Content = decryptedContent
			log.Printf("Decrypted message from %s: %s", c.Username, msg.Content)
		}

		msg.Username = c.Username
		msg.RoomID = c.Room.ID
		msg.Timestamp = time.Now()

		// Re-encrypt message for broadcasting
		if msg.Type == "message" {
			log.Printf("Re-encrypting message from %s for broadcast", c.Username)
			encryptedContent, err := em.Encrypt(msg.Content, c.Room.EncryptionKey)
			if err != nil {
				log.Printf("Encryption error for %s: %v", c.Username, err)
				continue
			}
			msg.Content = encryptedContent
			msg.Encrypted = true
		}

		log.Printf("Processing message from %s: %s (type: %s)", c.Username, msg.Content, msg.Type)

		msgBytes, _ := json.Marshal(msg)
		c.Room.Broadcast <- msgBytes
	}
}

// WritePump handles writing messages to the WebSocket
func (c *Client) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		log.Printf("WritePump exiting for client %s (%s)", c.Username, c.ID)
		ticker.Stop()
		c.Conn.Close()
	}()

	log.Printf("WritePump started for client %s (%s)", c.Username, c.ID)

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				log.Printf("Send channel closed for client %s", c.Username)
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			log.Printf("Sending message to client %s: %s", c.Username, string(message))

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				log.Printf("NextWriter error for client %s: %v", c.Username, err)
				return
			}
			w.Write(message)

			// Add queued messages to the current WebSocket message
			n := len(c.Send)
			for range n {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				log.Printf("Writer close error for client %s: %v", c.Username, err)
				return
			}

		case <-ticker.C:
			log.Printf("Sending ping to client %s", c.Username)
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("Ping error for client %s: %v", c.Username, err)
				return
			}
		}
	}
}
