package websocket

import (
	"log"
	"net/http"
	"zencial-chat/internal/chat"
	"zencial-chat/internal/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  2048, // Increased for key exchange data
	WriteBufferSize: 2048,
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
			log.Printf("Error reading connect message from %s: %v", r.RemoteAddr, err)

			// Send error response to client
			errorResponse := map[string]interface{}{
				"type":  "error",
				"error": "Failed to parse connection message: " + err.Error(),
			}
			conn.WriteJSON(errorResponse)
			return
		}

		if connectMsg.Type != "connect" {
			log.Printf("Invalid initial message type: %s from %s", connectMsg.Type, r.RemoteAddr)

			errorResponse := map[string]interface{}{
				"type":  "error",
				"error": "Expected 'connect' message type, got: " + connectMsg.Type,
			}
			conn.WriteJSON(errorResponse)
			return
		}

		log.Printf("New WebSocket connection: %s to room: %s from %s",
			connectMsg.Username, connectMsg.RoomID, r.RemoteAddr)

		// Validate required fields
		if connectMsg.Username == "" || connectMsg.RoomID == "" || connectMsg.RoomName == "" {
			log.Printf("Missing required connection fields from %s", r.RemoteAddr)

			errorResponse := map[string]interface{}{
				"type":  "error",
				"error": "Missing required fields: username, room_id, and room_name are required",
			}
			conn.WriteJSON(errorResponse)
			return
		}

		// Create client
		client := chat.NewClient(connectMsg.Username, conn)

		// Set public key bundle if provided
		if connectMsg.PublicKeyBundle != nil {
			client.SetPublicKeyBundle(connectMsg.PublicKeyBundle)
			log.Printf("✅ Client %s provided public key bundle for E2E encryption", connectMsg.Username)
		} else {
			log.Printf("⚠️  Client %s connected without public key bundle - E2E encryption unavailable", connectMsg.Username)
		}

		// Get or create room
		room := hub.GetOrCreateRoom(connectMsg.RoomID, connectMsg.RoomName, connectMsg.Password)
		client.Room = room

		// Log room info
		roomInfo := room.GetRoomInfo()
		log.Printf("📊 Room %s info: %v", connectMsg.RoomID, roomInfo)

		// Start goroutines for handling client first
		go client.WritePump()
		go client.ReadPump()

		// Register client to room (this will trigger broadcasts)
		room.Register <- client

		// Log successful connection
		log.Printf("✅ Client %s successfully connected to room %s", connectMsg.Username, connectMsg.RoomID)
	}
}
