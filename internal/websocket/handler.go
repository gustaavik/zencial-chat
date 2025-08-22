package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
	"zencial-chat/internal/chat"
	"zencial-chat/internal/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:   1024,
	WriteBufferSize:  1024,
	HandshakeTimeout: 10 * time.Second,
	CheckOrigin: func(r *http.Request) bool {
		// In production, implement proper origin checking
		log.Printf("WebSocket connection from origin: %s", r.Header.Get("Origin"))
		return true
	},
}

// HandleWebSocket returns a handler function for WebSocket connections
func HandleWebSocket(hub *chat.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("WebSocket upgrade attempt from %s", r.RemoteAddr)

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}

		log.Printf("WebSocket connection established with %s", r.RemoteAddr)

		// Set a deadline for reading the initial connect message
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		// Read initial connection message
		var connectMsg models.ConnectMessage
		if err := conn.ReadJSON(&connectMsg); err != nil {
			log.Printf("Error reading connect message from %s: %v", r.RemoteAddr, err)
			conn.Close()
			return
		}

		log.Printf("Received connect message: %+v", connectMsg)

		if connectMsg.Type != "connect" {
			log.Printf("Invalid initial message type from %s: %s", r.RemoteAddr, connectMsg.Type)
			conn.WriteJSON(map[string]string{
				"error": "Invalid initial message type",
			})
			conn.Close()
			return
		}

		// Validate required fields
		if connectMsg.Username == "" || connectMsg.RoomID == "" || connectMsg.RoomName == "" || connectMsg.Password == "" {
			log.Printf("Missing required fields in connect message from %s", r.RemoteAddr)
			conn.WriteJSON(map[string]string{
				"error": "Missing required fields",
			})
			conn.Close()
			return
		}

		log.Printf("Connecting user: %s to room: %s", connectMsg.Username, connectMsg.RoomID)

		// Create client
		client := chat.NewClient(connectMsg.Username, conn)
		log.Printf("Created client: %s (%s)", client.Username, client.ID)

		// Get or create room
		room := hub.GetOrCreateRoom(connectMsg.RoomID, connectMsg.RoomName, connectMsg.Password)
		client.Room = room
		log.Printf("Client %s assigned to room %s", client.Username, room.ID)

		// Clear the read deadline since ReadPump will set its own
		conn.SetReadDeadline(time.Time{})

		// Register client to room
		log.Printf("Registering client %s to room %s", client.Username, room.ID)
		room.Register <- client

		// Start goroutines for handling client
		log.Printf("Starting ReadPump and WritePump for client %s", client.Username)
		go client.WritePump()
		go client.ReadPump()

		// Send a confirmation message
		confirmMsg := models.Message{
			Type:      "connection_confirmed",
			Content:   "Successfully connected to room",
			Username:  "System",
			RoomID:    room.ID,
			Timestamp: time.Now(),
			Encrypted: false,
		}

		msgBytes, _ := json.Marshal(confirmMsg)
		select {
		case client.Send <- msgBytes:
			log.Printf("Sent connection confirmation to client %s", client.Username)
		default:
			log.Printf("Failed to send connection confirmation to client %s", client.Username)
		}

		log.Printf("WebSocket handler completed for client %s", client.Username)
	}
}
