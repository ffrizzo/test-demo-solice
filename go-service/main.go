package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-service/config"
	"go-service/internal/server"
)

func main() {
	cfg := config.LoadConfig()
	srv := server.New(server.Config{
		Port:           cfg.Port,
		BackendAPIURL:  cfg.BackendAPIURL,
		JWTAccessToken: cfg.JWTAccessToken,
	})

	// Start server in a goroutine
	go func() {
		log.Printf("Go PDF Report Service starting on %s", srv.Addr())
		log.Printf("Backend API URL: %s", cfg.BackendAPIURL)
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
