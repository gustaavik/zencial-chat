package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

// Manager handles AES encryption/decryption
type Manager struct{}

// NewManager creates a new encryption manager
func NewManager() *Manager {
	return &Manager{}
}

// DeriveKey derives an AES key from a password using PBKDF2
func (m *Manager) DeriveKey(password string, salt []byte) []byte {
	// Use PBKDF2 with SHA256, 10000 iterations for AES-256 (32 bytes)
	return pbkdf2.Key([]byte(password), salt, 10000, 32, sha256.New)
}

// GenerateSalt generates a random salt for key derivation
func (m *Manager) GenerateSalt() ([]byte, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	return salt, err
}

// Encrypt encrypts plaintext using AES-256-CBC
func (m *Manager) Encrypt(plaintext string, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("key must be 32 bytes for AES-256")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Add PKCS7 padding
	paddedText := m.addPKCS7Padding([]byte(plaintext), aes.BlockSize)

	// Generate random IV
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	// Encrypt
	mode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(paddedText))
	mode.CryptBlocks(ciphertext, paddedText)

	// Prepend IV to ciphertext and encode to base64
	result := append(iv, ciphertext...)
	return base64.StdEncoding.EncodeToString(result), nil
}

// Decrypt decrypts ciphertext using AES-256-CBC
func (m *Manager) Decrypt(ciphertext string, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("key must be 32 bytes for AES-256")
	}

	// Decode from base64
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	if len(data) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Extract IV and ciphertext
	iv := data[:aes.BlockSize]
	cipherData := data[aes.BlockSize:]

	if len(cipherData)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of block size")
	}

	// Decrypt
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(cipherData))
	mode.CryptBlocks(plaintext, cipherData)

	// Remove PKCS7 padding
	unpaddedText, err := m.removePKCS7Padding(plaintext)
	if err != nil {
		return "", err
	}

	return string(unpaddedText), nil
}

// addPKCS7Padding adds PKCS7 padding to data
func (m *Manager) addPKCS7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	return append(data, padtext...)
}

// removePKCS7Padding removes PKCS7 padding from data
func (m *Manager) removePKCS7Padding(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("data is empty")
	}

	padding := int(data[len(data)-1])
	if padding > len(data) || padding == 0 {
		return nil, errors.New("invalid padding")
	}

	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}

	return data[:len(data)-padding], nil
}
