package api

import (
	"context"
	"log"
	"net/http"
	"pocketadmin/agent/internal/system"
	"time"
)

/*
server.go (Phase 1)

Responsibilities:
- Create and configure the HTTP server
- Register routes
- Handle graceful shutdown

Explicitly OUT OF SCOPE:
- Authentication
- Authorization
- Business logic
*/

type Server struct {
	httpServer *http.Server
}

// NewServer creates a new HTTP API server.
// Authentication will be added later via middleware.
func NewServer(addr string, collector *system.Collector) *Server {
	mux := http.NewServeMux()
	handlers := NewHandlers(collector)

	// Route registration
	mux.HandleFunc("/api/v1/health", handlers.HealthHandler)
	mux.HandleFunc("/api/v1/metrics", handlers.MetricsHandler)
	mux.HandleFunc("/api/v1/command", handlers.CommandHandler)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,

		// Conservative defaults to protect the agent
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
	}
}

// Start runs the HTTP server (blocking).
func (s *Server) Start() error {
	log.Println("PocketAdmin API listening on", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down PocketAdmin API")
	return s.httpServer.Shutdown(ctx)
}
