package seeder

import (
	"context"
	"log"

	ent "github.com/ZethicTech/bank-backend-base/ent/generated"
)

func SeedUsers(client *ent.Client) {
	ctx := context.Background()

	// Check if users already seeded
	count, err := client.User.Query().Count(ctx)
	if err != nil {
		log.Fatalf("failed to count users: %v", err)
	}

	if count > 0 {
		log.Println("Users already seeded. Skipping...")
		return
	}

	// Insert seed data
	_, err = client.User.
		Create().
		SetEmployeeNo("john").
		SetName("Admin User").
		SetEmail("admin@example.com").
		SetStatus("active").
		SetRole("admin").
		Save(ctx)

	if err != nil {
		log.Fatalf("failed to seed user: %v", err)
	}

	log.Println("✅ Seeded users successfully")
}
