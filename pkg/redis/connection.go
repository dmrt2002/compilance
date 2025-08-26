package redis

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"

	"github.com/ZethicTech/micro-influencer-manager/internal/config"
)

// NewRedisClient creates a new Redis client using configuration
func NewRedisClient(cfg *config.Config) (*redis.Client, error) {
	// Parse port as integer
	port, err := strconv.Atoi(cfg.Redis.Port)
	if err != nil {
		return nil, fmt.Errorf("invalid Redis port: %w", err)
	}

	// Create Redis client
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return client, nil
}
