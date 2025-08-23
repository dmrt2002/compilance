package services

import (
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	ent "github.com/ZethicTech/bank-backend-base/ent/generated"
	"github.com/ZethicTech/bank-backend-base/internal/auth/utils"
	"github.com/ZethicTech/bank-backend-base/internal/config"
	"github.com/ZethicTech/bank-backend-base/pkg/logger"
)

// AuthService handles authentication related business logic
type AuthService struct {
	sessionManager *utils.TokenSessionManager
	cfg            *config.Config
	log            zerolog.Logger
}

// NewAuthService creates a new authentication service
func NewAuthService(ent *ent.Client, redisClient *redis.Client, cfg *config.Config) *AuthService {
	return &AuthService{
		sessionManager: utils.NewTokenSessionManager(cfg, ent, redisClient),
		cfg:            cfg,
		log:            logger.GetLogger("AuthService"),
	}
}

// GetSessionManager returns the session manager
func (a *AuthService) GetSessionManager() *utils.TokenSessionManager {
	return a.sessionManager
}
