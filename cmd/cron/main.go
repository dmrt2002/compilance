package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/pkg/database"
)

func cleanupOldSessions() {
	log.Println("🧹 Cleaning up old sessions at", time.Now())
	// Add logic here using entClient if needed
}

func run() error {
	log.Println("🚀 Starting cron scheduler...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	// Setup Ent (DB) client
	entClient, err := database.SetupEntClient(cfg)
	if err != nil {
		return err
	}
	defer entClient.Close()

	// Setup cron
	c := cron.New()

	// Run every 10 seconds for test; switch to "* * * * *" for 1 min in prod
	_, err = c.AddFunc("@every 10s", func() {
		log.Println("✅ Running scheduled task...")
		cleanupOldSessions()
	})
	if err != nil {
		return err
	}

	defer c.Stop()
	c.Start()

	// Wait for SIGINT/SIGTERM
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("🛑 Cron scheduler shutting down...")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("❌ Cron scheduler failed: %v", err)
	}
}
