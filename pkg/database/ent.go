package database

import (
	"fmt"

	// Import mysql driver for side effects to register MySQL driver
	_ "github.com/go-sql-driver/mysql"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
)

func SetupEntClient(cfg *config.Config) (*ent.Client, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	client, err := ent.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("ent.Open error: %w", err)
	}

	return client, nil
}
