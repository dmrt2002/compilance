package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/pkg/database"
	"github.com/ZethicTech/micro-influencer-manager/pkg/queue"
	"github.com/ZethicTech/micro-influencer-manager/pkg/redis"
)

// run encapsulates the main worker logic, returning an error if any setup or
// critical operation fails. This pattern ensures defers are always executed.
func run() error {
	log.Println("Starting worker...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Setup Ent (DB) client
	entClient, err := database.SetupEntClient(cfg)
	if err != nil {
		return fmt.Errorf("failed to setup DB: %w", err)
	}
	// Defer closing the entClient only after it's successfully initialized.
	// This will run when the `run` function exits.
	defer func() {
		if err := entClient.Close(); err != nil {
			log.Printf("Error closing Ent client: %v", err)
		}
	}()

	// Setup Redis (optional)
	redisClient, err := redis.NewRedisClient(cfg)
	if err != nil {
		// If Redis setup fails, we just return the error.
		// entClient will be closed by its defer.
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}
	// Defer closing the redisClient only after it's successfully initialized.
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("Error closing Redis client: %v", err)
		}
	}()

	// Create a context to gracefully stop the worker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Ensure the context is cancelled when `run` exits

	// Trap SIGINT/SIGTERM in a goroutine
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig // Block until a signal is received
		log.Println("Worker shutdown signal received")
		cancel() // Signal the worker to stop via the context
	}()

	// Start your worker logic.
	// You can pass entClient and redisClient if your startWorker needs them:
	// startWorker(ctx, entClient, redisClient)
	startWorker(ctx, cfg) // Pass the configuration as the second argument

	log.Println("Worker gracefully shut down.")
	return nil // Return nil if everything completed without a critical error
}

func main() {
	// Call the run function and handle any returned errors centrally.
	if err := run(); err != nil {
		log.Fatalf("Worker failed to start or encountered a critical error: %v", err)
	}
}

func startWorker(ctx context.Context, cfg *config.Config) {
	server := queue.NewAsynqServerFromConfig(cfg) // ✅ use full config

	go func() {
		queue.StartAsynqWorker(server)
	}()

	<-ctx.Done()
	log.Println("Context cancelled, shutting down Asynq server...")
	server.Shutdown()
}
