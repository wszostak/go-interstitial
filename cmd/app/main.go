package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	sessions := newSessionStore()
	sessions.startCleanup(30*time.Minute, 24*time.Hour)

	handlers := newAppHandlers(cfg, sessions)

	mux := http.NewServeMux()
	handlers.register(mux)

	server := &http.Server{
		Addr:    ":8000",
		Handler: mux,
	}

	log.Println("listening on :8000")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
