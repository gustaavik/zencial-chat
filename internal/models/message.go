package models

import "time"

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	Username  string    `json:"username"`
	RoomID    string    `json:"room_id"`
	Timestamp time.Time `json:"timestamp"`
	Encrypted bool      `json:"encrypted"`
}

// ConnectMessage represents initial connection data
type ConnectMessage struct {
	Type     string `json:"type"`
	Username string `json:"username"`
	RoomID   string `json:"room_id"`
	RoomName string `json:"room_name"`
	Password string `json:"password"`
}
