# Secure Chat Application

A real-time encrypted chat application built with Go, WebSockets, and AES-256 encryption.

## Features

- 🔐 AES-256-CBC encryption for all messages
- 🌐 Real-time WebSocket communication
- 👥 Multiple clients per room support
- 🚫 No server-side message storage
- 🏗️ Clean, modular architecture

## Quick Start

1. **Clone and setup:**

   ```bash
   git clone <repository>
   cd secure-chat
   go mod download
   ```

2. **Run the application:**

   ```bash
   go run cmd/server/main.go
   ```

3. **Open your browser:**
   Navigate to `http://localhost:8080`

## Project Structure

- `cmd/` - Main applications
- `internal/` - Private application code
- `pkg/` - Shared library code
- `web/` - Web UI components

## Security

- Password-based key derivation (PBKDF2)
- Random IV generation per message
- PKCS7 padding for proper encryption
- Memory-only message storage

```

```
