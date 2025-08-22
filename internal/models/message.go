package models

import "time"

// Message represents a chat message with hybrid encryption
type Message struct {
	Type          string            `json:"type"`
	Content       string            `json:"content"`
	Username      string            `json:"username"`
	RoomID        string            `json:"room_id"`
	Timestamp     time.Time         `json:"timestamp"`
	Encrypted     bool              `json:"encrypted"`
	EncryptedKeys map[string]string `json:"encrypted_keys,omitempty"` // username -> encrypted AES key
}

// ConnectMessage represents initial connection data
type ConnectMessage struct {
	Type      string `json:"type"`
	Username  string `json:"username"`
	RoomID    string `json:"room_id"`
	RoomName  string `json:"room_name"`
	PublicKey string `json:"public_key"` // RSA public key in PEM format
}

// KeyExchangeMessage for sharing public keys
type KeyExchangeMessage struct {
	Type      string `json:"type"`
	Username  string `json:"username"`
	PublicKey string `json:"public_key"`
	RoomID    string `json:"room_id"`
}

// UserInfo holds user information including public key
type UserInfo struct {
	Username  string `json:"username"`
	PublicKey string `json:"public_key"`
}
