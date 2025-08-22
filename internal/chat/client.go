package chat

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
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
		log.Printf("ReadPump exiting for client %s", c.Username)
		c.Room.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var msg models.Message
		if err := c.Conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		log.Printf("Received message from %s: Type=%s, Content=%s, Encrypted=%v",
			c.Username, msg.Type, msg.Content, msg.Encrypted)

		// For now, let's just handle plain text messages
		// Skip decryption entirely to avoid errors
		if msg.Type == "message" {
			msg.Username = c.Username
			msg.RoomID = c.Room.ID
			msg.Timestamp = time.Now()
			msg.Encrypted = false // Keep it simple - no encryption for now

			log.Printf("Broadcasting message from %s: %s", c.Username, msg.Content)

			msgBytes, _ := json.Marshal(msg)
			c.Room.Broadcast <- msgBytes
		}
	}
}

// WritePump handles writing messages to the WebSocket
func (c *Client) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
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
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
