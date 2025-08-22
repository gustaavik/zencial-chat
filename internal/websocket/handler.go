package websocket

import (
	"log"
	"net/http"
	"zencial-chat/internal/chat"
	"zencial-chat/internal/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// In production, implement proper origin checking
		return true
	},
}

// HandleWebSocket returns a handler function for WebSocket connections
func HandleWebSocket(hub *chat.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}
		defer conn.Close()

		// Read initial connection message
		var connectMsg models.ConnectMessage
		if err := conn.ReadJSON(&connectMsg); err != nil {
			log.Printf("Error reading connect message: %v", err)
			return
		}

		log.Printf("New WebSocket connection: %s", connectMsg.Username)

		if connectMsg.Type != "connect" {
			log.Printf("Invalid initial message type: %s", connectMsg.Type)
			return
		}

		if connectMsg.PublicKey == "" {
			log.Printf("No public key provided by user: %s", connectMsg.Username)
			return
		}

		log.Printf("Connecting user: %s to room: %s with public key", connectMsg.Username, connectMsg.RoomID)

		// Create client with public key
		client := chat.NewClient(connectMsg.Username, connectMsg.PublicKey, conn)

		// Get or create room (no password needed)
		room := hub.GetOrCreateRoom(connectMsg.RoomID, connectMsg.RoomName)
		client.Room = room

		// Register client to room
		room.Register <- client

		// Start goroutines for handling client
		go client.WritePump()
		go client.ReadPump()
	}
}
