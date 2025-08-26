package middleware

import (
	"context"
	"errors"
	"log"

	redisLib "github.com/redis/go-redis/v9"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/google/uuid"
)

var (
	ErrMissingSession    = errors.New("session ID is missing or invalid")
	ErrSessionInvalid    = errors.New("session expired or invalid")
	ErrUserNotFound      = errors.New("user not found")
	ErrFailedSessionRead = errors.New("failed to validate session")
)

// GetUserFromSession validates session ID and retrieves the user
func GetUserFromSession(ctx context.Context, redis *redisLib.Client, entClient *ent.Client, sessionID string) (*ent.User, error) {
	if sessionID == "" {
		return nil, ErrMissingSession
	}

	log.Default().Println("Validating session ID:", sessionID)

	userID, err := redis.Get(ctx, "session:"+sessionID).Result()
	if err == redisLib.Nil {
		return nil, ErrSessionInvalid
	} else if err != nil {
		return nil, ErrFailedSessionRead
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user, err := entClient.User.Get(ctx, userUUID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}
