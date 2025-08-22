package main

import (
	"log"
	"net/http"
	"zencial-chat/internal/chat"
	"zencial-chat/internal/websocket"
	"zencial-chat/web"
)

func main() {
	// Initialize chat hub
	hub := chat.NewHub()
	go hub.Run()

	// Setup routes
	http.HandleFunc("/", web.ServeHome)
	http.HandleFunc("/ws", websocket.HandleWebSocket(hub))

	// Serve static files
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))

	// Start server
	log.Println("🚀 Secure Chat Server starting on :8080")
	log.Println("📱 Open http://localhost:8080 in your browser")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
