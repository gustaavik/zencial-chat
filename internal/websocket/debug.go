package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
	"zencial-chat/internal/models"

	"github.com/gorilla/websocket"
)

// var upgrader = websocket.Upgrader{
// 	ReadBufferSize:  2048,
// 	WriteBufferSize: 2048,
// 	CheckOrigin: func(r *http.Request) bool {
// 		// Allow all origins for testing
// 		return true
// 	},
// }

// HandleWebSocketDebug returns a simplified handler for debugging
func HandleWebSocketDebug() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("🔧 DEBUG: WebSocket upgrade request from %s", r.RemoteAddr)

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("❌ DEBUG: WebSocket upgrade error: %v", err)
			return
		}

		log.Printf("✅ DEBUG: WebSocket connection established")

		// Immediately send a test message to verify connection
		testMsg := map[string]interface{}{
			"type":      "debug",
			"message":   "Connection established successfully",
			"timestamp": time.Now().Unix(),
		}

		if err := conn.WriteJSON(testMsg); err != nil {
			log.Printf("❌ DEBUG: Failed to send test message: %v", err)
			conn.Close()
			return
		}

		log.Printf("✅ DEBUG: Sent initial test message")

		// Handle the connection in a separate goroutine
		go handleDebugConnection(conn)
	}
}

func handleDebugConnection(conn *websocket.Conn) {
	defer func() {
		log.Printf("🔌 DEBUG: Closing WebSocket connection")
		conn.Close()
	}()

	// Set timeouts
	conn.SetReadLimit(2048)
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping/pong to keep connection alive
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					log.Printf("⚠️ DEBUG: Failed to send ping: %v", err)
					return
				}
			}
		}
	}()

	log.Printf("📖 DEBUG: Starting message reading loop")

	for {
		// Read message
		var rawMsg map[string]interface{}
		if err := conn.ReadJSON(&rawMsg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("❌ DEBUG: Unexpected WebSocket close error: %v", err)
			} else {
				log.Printf("ℹ️ DEBUG: WebSocket read error (normal close): %v", err)
			}
			break
		}

		log.Printf("📥 DEBUG: Received raw message: %+v", rawMsg)

		msgType, ok := rawMsg["type"].(string)
		if !ok {
			log.Printf("⚠️ DEBUG: Message missing type field")
			continue
		}

		switch msgType {
		case "connect":
			handleDebugConnect(conn, rawMsg)
		case "message":
			handleDebugMessage(conn, rawMsg)
		case "ping":
			handleDebugPing(conn)
		default:
			log.Printf("❓ DEBUG: Unknown message type: %s", msgType)
		}
	}
}

func handleDebugConnect(conn *websocket.Conn, rawMsg map[string]interface{}) {
	log.Printf("🔗 DEBUG: Processing connect message")

	// Parse connect message
	var connectMsg models.ConnectMessage
	msgBytes, _ := json.Marshal(rawMsg)
	if err := json.Unmarshal(msgBytes, &connectMsg); err != nil {
		log.Printf("❌ DEBUG: Failed to parse connect message: %v", err)

		errorResponse := map[string]interface{}{
			"type":  "error",
			"error": "Failed to parse connect message: " + err.Error(),
		}
		conn.WriteJSON(errorResponse)
		return
	}

	log.Printf("✅ DEBUG: Connect message parsed successfully")
	log.Printf("   Username: %s", connectMsg.Username)
	log.Printf("   Room ID: %s", connectMsg.RoomID)
	log.Printf("   Room Name: %s", connectMsg.RoomName)
	log.Printf("   Has PublicKeyBundle: %v", connectMsg.PublicKeyBundle != nil)

	// Send success response
	successResponse := map[string]interface{}{
		"type":      "connect_success",
		"message":   "Connected successfully",
		"username":  connectMsg.Username,
		"room_id":   connectMsg.RoomID,
		"room_name": connectMsg.RoomName,
		"timestamp": time.Now().Unix(),
	}

	if err := conn.WriteJSON(successResponse); err != nil {
		log.Printf("❌ DEBUG: Failed to send connect success: %v", err)
		return
	}

	log.Printf("✅ DEBUG: Sent connect success response")

	// Send a test user_joined message
	userJoinedMsg := map[string]interface{}{
		"type":      "user_joined",
		"username":  connectMsg.Username,
		"room_id":   connectMsg.RoomID,
		"timestamp": time.Now().Unix(),
		"message":   "User joined the room",
	}

	if err := conn.WriteJSON(userJoinedMsg); err != nil {
		log.Printf("❌ DEBUG: Failed to send user_joined: %v", err)
		return
	}

	log.Printf("✅ DEBUG: Sent user_joined message")
}

func handleDebugMessage(conn *websocket.Conn, rawMsg map[string]interface{}) {
	log.Printf("💬 DEBUG: Processing chat message")

	content, ok := rawMsg["content"].(string)
	if !ok {
		log.Printf("⚠️ DEBUG: Message missing content field")
		return
	}

	log.Printf("📝 DEBUG: Message content: %s", content)

	// Echo the message back
	echoResponse := map[string]interface{}{
		"type":      "message",
		"content":   "Echo: " + content,
		"username":  "DEBUG_SERVER",
		"timestamp": time.Now().Unix(),
		"encrypted": false,
	}

	if err := conn.WriteJSON(echoResponse); err != nil {
		log.Printf("❌ DEBUG: Failed to send echo: %v", err)
		return
	}

	log.Printf("✅ DEBUG: Sent echo response")
}

func handleDebugPing(conn *websocket.Conn) {
	log.Printf("🏓 DEBUG: Received ping, sending pong")

	pongResponse := map[string]interface{}{
		"type":      "pong",
		"timestamp": time.Now().Unix(),
	}

	if err := conn.WriteJSON(pongResponse); err != nil {
		log.Printf("❌ DEBUG: Failed to send pong: %v", err)
	}
}
