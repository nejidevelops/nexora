package main

import (
	"log"
	"net/http"

	"github.com/nejidevelops/nexora/backend/internal/transport"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := transport.Upgrade(w, r)
		if err != nil {
			log.Printf("Websocket handshake failed: %v", err)
			return
		}

		log.Printf("Websocket connection established: %s", conn.RemoteAddr())

		if err := transport.HandleConnection(conn); err != nil {
			log.Printf("Connection error: %v", err)
		}
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Nexora chat server starting on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
