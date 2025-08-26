package models

import "time"

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"` // "message", "user_joined", "user_left", "connection_confirmed"
	Content   string    `json:"content"`
	Username  string    `json:"username"`
	RoomID    string    `json:"room_id"`
	Timestamp time.Time `json:"timestamp"`
	Encrypted bool      `json:"encrypted"`

	// Signal-like encryption fields
	EncryptedContent  *EncryptedMessage            `json:"encryptedContent,omitempty"`
	EncryptedMessages map[string]*EncryptedMessage `json:"encryptedMessages,omitempty"`
	TargetUser        string                       `json:"targetUser,omitempty"`
}

// EncryptedMessage represents an encrypted message using Signal-like protocol
type EncryptedMessage struct {
	Header struct {
		SendingChainLength  int `json:"sendingChainLength"`
		PreviousChainLength int `json:"previousChainLength"`
	} `json:"header"`
	IV         []int `json:"iv"`
	Ciphertext []int `json:"ciphertext"`
}

// ConnectMessage represents initial connection data
type ConnectMessage struct {
	Type            string           `json:"type"`
	Username        string           `json:"username"`
	RoomID          string           `json:"room_id"`
	RoomName        string           `json:"room_name"`
	Password        string           `json:"password"`
	PublicKeyBundle *PublicKeyBundle `json:"publicKeyBundle,omitempty"`
}

// PublicKeyBundle represents a user's public keys for Signal-like encryption
type PublicKeyBundle struct {
	IdentityKey    []int            `json:"identityKey"`
	Prekey         *PrekeyInfo      `json:"prekey"`
	OneTimePrekeys map[string][]int `json:"oneTimePrekeys"`
}

// PrekeyInfo represents prekey information
type PrekeyInfo struct {
	ID        int   `json:"id"`
	PublicKey []int `json:"publicKey"`
}

// KeyExchangeMessage represents key exchange protocol messages
type KeyExchangeMessage struct {
	Type                  string           `json:"type"`
	Username              string           `json:"username,omitempty"`
	TargetUser            string           `json:"targetUser"`
	EphemeralKey          []int            `json:"ephemeralKey,omitempty"`
	SenderPublicKeyBundle *PublicKeyBundle `json:"senderPublicKeyBundle,omitempty"`
	Success               bool             `json:"success,omitempty"`
	RoomID                string           `json:"room_id,omitempty"`
	Timestamp             time.Time        `json:"timestamp,omitempty"`
}

// SignalMessage represents a message encrypted with Signal protocol
type SignalMessage struct {
	Type              string                       `json:"type"`
	Content           string                       `json:"content"`
	Username          string                       `json:"username"`
	RoomID            string                       `json:"room_id"`
	Timestamp         time.Time                    `json:"timestamp"`
	Encrypted         bool                         `json:"encrypted"`
	EncryptedMessages map[string]*EncryptedMessage `json:"encryptedMessages"`
}
