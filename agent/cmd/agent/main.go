package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"pocketadmin/agent/internal/api"
	"pocketadmin/agent/internal/system"
)

func main() {
	// 1. Create a new collector
	collector := system.NewCollector()

	// 2. Start background updates every 3 seconds
	collector.Start()

	server := api.NewServer(":8080", collector)

	fmt.Println("PocketAdmin agent listening on :8080")

	// Channel to receive server errors
	serverErr := make(chan error, 1)

	// Run server in its own goroutine
	go func() {
		if err := server.Start(); err != nil {
			serverErr <- err
		}
	}()

	// Channel to listen for interrupt signals (Ctrl+C, SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	
	// Wait for either server error or shutdown signal
	select {
	case err := <-serverErr:
		fmt.Printf("Server error: %v\n", err)
	case sig := <-quit:
		fmt.Printf("\nReceived signal: %v. Shutting down gracefully...\n", sig)
		
		// Create context with timeout for graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		
		if err := server.Shutdown(ctx); err != nil {
			fmt.Printf("[Main Worker] Error during shutdown: %v\n", err)
		} else {
			fmt.Println("[Main Worker] Server shut down successfully")
		}
	}
	fmt.Println("[Main Worker] PocketAdmin agent stopped")
}
