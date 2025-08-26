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
	ID              string
	Username        string
	Conn            *websocket.Conn
	Room            *Room
	Send            chan []byte
	PublicKeyBundle *models.PublicKeyBundle
	mu              sync.RWMutex
}

// NewClient creates a new client
func NewClient(username string, conn *websocket.Conn) *Client {
	return &Client{
		ID:       generateClientID(),
		Username: username,
		Conn:     conn,
		Send:     make(chan []byte, 512), // Increased buffer size
	}
}

// generateClientID generates a unique client ID
func generateClientID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// SetPublicKeyBundle sets the client's public key bundle
func (c *Client) SetPublicKeyBundle(bundle *models.PublicKeyBundle) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.PublicKeyBundle = bundle
}

// GetPublicKeyBundle gets the client's public key bundle
func (c *Client) GetPublicKeyBundle() *models.PublicKeyBundle {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.PublicKeyBundle
}

// ReadPump handles reading messages from the WebSocket
func (c *Client) ReadPump() {
	defer func() {
		c.Room.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(2048) // Increased for key exchange messages
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		// Read raw message to determine type
		var rawMsg map[string]interface{}
		if err := c.Conn.ReadJSON(&rawMsg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		msgType, ok := rawMsg["type"].(string)
		if !ok {
			log.Printf("Invalid message type from %s", c.Username)
			continue
		}

		// Handle different message types
		switch msgType {
		case "message":
			c.handleRegularMessage(rawMsg)
		case "signal_message":
			c.handleSignalMessage(rawMsg)
		case "key_exchange_request":
			c.handleKeyExchangeRequest(rawMsg)
		case "key_exchange_response":
			c.handleKeyExchangeResponse(rawMsg)
		case "key_exchange_complete":
			c.handleKeyExchangeComplete(rawMsg)
		case "public_key_bundle":
			c.handlePublicKeyBundle(rawMsg)
		default:
			log.Printf("Unknown message type: %s from %s", msgType, c.Username)
		}
	}
}

// handleRegularMessage handles regular chat messages
func (c *Client) handleRegularMessage(rawMsg map[string]interface{}) {
	var msg models.Message
	if err := c.remarshalMessage(rawMsg, &msg); err != nil {
		log.Printf("Error parsing regular message: %v", err)
		return
	}

	msg.Username = c.Username
	msg.RoomID = c.Room.ID
	msg.Timestamp = time.Now()

	log.Printf("Regular message from %s: %s", c.Username, msg.Content)

	msgBytes, _ := json.Marshal(msg)
	c.Room.Broadcast <- msgBytes
}

// handleSignalMessage handles Signal-encrypted messages
func (c *Client) handleSignalMessage(rawMsg map[string]interface{}) {
	var signalMsg models.SignalMessage
	if err := c.remarshalMessage(rawMsg, &signalMsg); err != nil {
		log.Printf("Error parsing signal message: %v", err)
		return
	}

	signalMsg.Username = c.Username
	signalMsg.RoomID = c.Room.ID
	signalMsg.Timestamp = time.Now()

	log.Printf("Signal message from %s with %d encrypted versions",
		c.Username, len(signalMsg.EncryptedMessages))

	// Route encrypted messages to specific recipients
	for targetUsername, encryptedContent := range signalMsg.EncryptedMessages {
		targetClient := c.Room.GetClientByUsername(targetUsername)
		if targetClient != nil {
			// Create message for specific recipient
			targetMsg := models.Message{
				Type:             "message",
				Content:          "", // Empty - will be decrypted client-side
				Username:         c.Username,
				RoomID:           c.Room.ID,
				Timestamp:        signalMsg.Timestamp,
				Encrypted:        true,
				EncryptedContent: encryptedContent,
			}

			msgBytes, _ := json.Marshal(targetMsg)
			select {
			case targetClient.Send <- msgBytes:
				log.Printf("Sent encrypted message from %s to %s", c.Username, targetUsername)
			default:
				log.Printf("Failed to send encrypted message to %s", targetUsername)
			}
		}
	}
}

// handleKeyExchangeRequest handles key exchange initiation
func (c *Client) handleKeyExchangeRequest(rawMsg map[string]interface{}) {
	var keyMsg models.KeyExchangeMessage
	if err := c.remarshalMessage(rawMsg, &keyMsg); err != nil {
		log.Printf("Error parsing key exchange request: %v", err)
		return
	}

	keyMsg.Username = c.Username
	keyMsg.RoomID = c.Room.ID
	keyMsg.Timestamp = time.Now()

	log.Printf("Key exchange request from %s to %s", c.Username, keyMsg.TargetUser)

	// Forward to target user
	targetClient := c.Room.GetClientByUsername(keyMsg.TargetUser)
	if targetClient != nil {
		msgBytes, _ := json.Marshal(keyMsg)
		select {
		case targetClient.Send <- msgBytes:
			log.Printf("Forwarded key exchange request to %s", keyMsg.TargetUser)
		default:
			log.Printf("Failed to forward key exchange request to %s", keyMsg.TargetUser)
		}
	}
}

// handleKeyExchangeResponse handles key exchange response
func (c *Client) handleKeyExchangeResponse(rawMsg map[string]interface{}) {
	var keyMsg models.KeyExchangeMessage
	if err := c.remarshalMessage(rawMsg, &keyMsg); err != nil {
		log.Printf("Error parsing key exchange response: %v", err)
		return
	}

	keyMsg.Username = c.Username
	keyMsg.RoomID = c.Room.ID
	keyMsg.Timestamp = time.Now()

	log.Printf("Key exchange response from %s to %s (success: %v)",
		c.Username, keyMsg.TargetUser, keyMsg.Success)

	// Forward to target user
	targetClient := c.Room.GetClientByUsername(keyMsg.TargetUser)
	if targetClient != nil {
		msgBytes, _ := json.Marshal(keyMsg)
		select {
		case targetClient.Send <- msgBytes:
			log.Printf("Forwarded key exchange response to %s", keyMsg.TargetUser)
		default:
			log.Printf("Failed to forward key exchange response to %s", keyMsg.TargetUser)
		}
	}
}

// handleKeyExchangeComplete handles key exchange completion
func (c *Client) handleKeyExchangeComplete(rawMsg map[string]interface{}) {
	var keyMsg models.KeyExchangeMessage
	if err := c.remarshalMessage(rawMsg, &keyMsg); err != nil {
		log.Printf("Error parsing key exchange complete: %v", err)
		return
	}

	keyMsg.Username = c.Username
	keyMsg.RoomID = c.Room.ID
	keyMsg.Timestamp = time.Now()

	log.Printf("Key exchange complete from %s to %s", c.Username, keyMsg.TargetUser)

	// Forward to target user
	targetClient := c.Room.GetClientByUsername(keyMsg.TargetUser)
	if targetClient != nil {
		msgBytes, _ := json.Marshal(keyMsg)
		select {
		case targetClient.Send <- msgBytes:
			log.Printf("Forwarded key exchange complete to %s", keyMsg.TargetUser)
		default:
			log.Printf("Failed to forward key exchange complete to %s", keyMsg.TargetUser)
		}
	}
}

// handlePublicKeyBundle handles public key bundle messages
func (c *Client) handlePublicKeyBundle(rawMsg map[string]interface{}) {
	var keyMsg models.KeyExchangeMessage
	if err := c.remarshalMessage(rawMsg, &keyMsg); err != nil {
		log.Printf("Error parsing public key bundle: %v", err)
		return
	}

	keyMsg.Username = c.Username
	keyMsg.RoomID = c.Room.ID
	keyMsg.Timestamp = time.Now()

	log.Printf("📤 Forwarding public key bundle from %s", c.Username)

	// Forward to all other clients in the room
	msgBytes, _ := json.Marshal(keyMsg)
	c.Room.Broadcast <- msgBytes
}
func (c *Client) remarshalMessage(rawMsg map[string]interface{}, target interface{}) error {
	msgBytes, err := json.Marshal(rawMsg)
	if err != nil {
		return err
	}
	return json.Unmarshal(msgBytes, target)
}

// WritePump handles writing messages to the WebSocket
func (c *Client) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
		log.Printf("📤 WritePump stopped for client %s", c.Username)
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				log.Printf("❌ Send channel closed for client %s", c.Username)
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Use NextWriter for better compatibility
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				log.Printf("❌ Failed to get NextWriter for client %s: %v", c.Username, err)
				return
			}

			if _, err := w.Write(message); err != nil {
				log.Printf("❌ Failed to write message to client %s: %v", c.Username, err)
				w.Close()
				return
			}

			// Add queued messages to the current WebSocket message
			n := len(c.Send)
			for i := 0; i < n; i++ {
				select {
				case queuedMsg := <-c.Send:
					w.Write([]byte{'\n'})
					w.Write(queuedMsg)
				default:
					break
				}
			}

			if err := w.Close(); err != nil {
				log.Printf("❌ Failed to close writer for client %s: %v", c.Username, err)
				return
			}

			log.Printf("✅ Successfully sent message to client %s", c.Username)

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("❌ Failed to send ping to client %s: %v", c.Username, err)
				return
			}
		}
	}
}
