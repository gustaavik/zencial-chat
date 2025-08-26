package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"time"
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

	// Add health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","protocol":"https","websocket":"wss"}`))
	})

	// Try to run HTTPS server
	if err := runHTTPSServer(); err != nil {
		log.Printf("⚠️  HTTPS failed: %v", err)
		log.Println("🔄 Falling back to HTTP mode...")
		runHTTPServer()
	}
}

func runHTTPSServer() error {
	// Generate or load certificate
	cert, err := generateOrLoadCertificate()
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr: ":8443",
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
		},
	}

	log.Println("🔐 Secure Chat Server starting with HTTPS...")
	log.Println("📱 Open https://localhost:8443 in your browser")
	log.Println("⚠️  You'll need to accept the self-signed certificate in Safari")
	log.Println("   Safari: Click 'Advanced' → 'Proceed to localhost (unsafe)'")

	return server.ListenAndServeTLS("", "")
}

func runHTTPServer() {
	log.Println("🚀 HTTP Chat Server starting on :8080")
	log.Println("📱 Open http://localhost:8080 in your browser")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func generateOrLoadCertificate() (tls.Certificate, error) {
	// Try to load existing certificate
	if cert, err := tls.LoadX509KeyPair("server.crt", "server.key"); err == nil {
		log.Println("✅ Using existing certificate files")
		return cert, nil
	}

	log.Println("🔧 Generating new self-signed certificate...")

	// Generate private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	// Create certificate template
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization:  []string{"Local Dev"},
			Country:       []string{"US"},
			Province:      []string{""},
			Locality:      []string{""},
			StreetAddress: []string{""},
			PostalCode:    []string{""},
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().Add(365 * 24 * time.Hour), // Valid for 1 year
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		DNSNames:    []string{"localhost"},
	}

	// Generate certificate
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return tls.Certificate{}, err
	}

	// Save certificate to file
	certOut, err := os.Create("server.crt")
	if err != nil {
		log.Printf("⚠️  Failed to create cert file: %v", err)
	} else {
		pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certDER})
		certOut.Close()
		log.Println("📁 Created server.crt")
	}

	// Save private key to file
	keyOut, err := os.Create("server.key")
	if err != nil {
		log.Printf("⚠️  Failed to create key file: %v", err)
	} else {
		privateKeyDER, _ := x509.MarshalPKCS8PrivateKey(privateKey)
		pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER})
		keyOut.Close()
		log.Println("📁 Created server.key")
	}

	// Create certificate for TLS
	cert := tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  privateKey,
	}

	log.Println("✅ Self-signed certificate generated successfully!")
	return cert, nil
}
