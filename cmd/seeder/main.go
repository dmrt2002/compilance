package main

import (
	"log"

	_ "github.com/lib/pq"

	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/internal/seeder"
	"github.com/ZethicTech/micro-influencer-manager/pkg/database"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	client, err := database.SetupEntClient(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer client.Close()

	// Run all seeders
	seeder.SeedUsers(client)

	log.Println("✅ Database seeding completed")
}
