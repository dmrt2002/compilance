package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ZethicTech/micro-influencer-manager/internal/di"
	"github.com/ZethicTech/micro-influencer-manager/internal/router"
	"github.com/ZethicTech/micro-influencer-manager/pkg/logger"
)

func run() error {

	logger.InitLogger("dev")
	app, err := di.InitializeApp()
	if err != nil {
		return fmt.Errorf("failed to initialize app dependencies: %w", err)
	}

	// Load configuration
	cfg := app.Config
	entClient := app.DB
	defer func() {
		if err := entClient.Close(); err != nil {
			log.Printf("Error closing Ent client: %v", err)
		}
	}()

	// Run migrations BEFORE initializing app
	// if err := database.RunMigrations(app.Config); err != nil {
	// 	return fmt.Errorf("failed to run migrations: %w", err)
	// }

	// Initialize Redis
	redisClient := app.RedisClient
	// Defer closing the redisClient only after it's successfully initialized.
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("Error closing Redis client: %v", err)
		}
	}()

	// Initialize router
	r := router.SetupRouter(app) // Renamed to 'r' to avoid conflict with package name

	// Configure server
	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log := logger.GetLogger("server")
	// Start server in a goroutine
	go func() {
		log.Info().Msgf("Starting server on port %s...", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("Server ListenAndServe failed")
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // Ensure the context is cancelled

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err) // Return error
	}

	log.Println("Server exited gracefully")
	return nil // No error
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("Server startup or shutdown failed: %v", err)
	}
}
