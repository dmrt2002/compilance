//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"

	"github.com/ZethicTech/bank-backend-base/ent/generated"
	"github.com/ZethicTech/bank-backend-base/internal/auth"
	authActionRegistry "github.com/ZethicTech/bank-backend-base/internal/auth/registry"
	"github.com/ZethicTech/bank-backend-base/internal/auth/utils"
	"github.com/ZethicTech/bank-backend-base/internal/config"
	"github.com/ZethicTech/bank-backend-base/internal/shared/middleware"
	userActionRegistry "github.com/ZethicTech/bank-backend-base/internal/user/registry"
	"github.com/ZethicTech/bank-backend-base/pkg/database"
	initRedis "github.com/ZethicTech/bank-backend-base/pkg/redis"
	"github.com/redis/go-redis/v9"
)

// AppDependencies contains global shared dependencies
type AppDependencies struct {
	Config         *config.Config
	DB             *generated.Client
	RedisClient    *redis.Client
	SessionManager *utils.TokenSessionManager
	UserActions    *userActionRegistry.UserActions
	AuthActions    *authActionRegistry.AuthActions
	AuthMiddleware *middleware.AuthMiddleware
}

// buildApp is the wire injector function (unexported)
func buildApp() (*AppDependencies, error) {
	wire.Build(
		config.LoadConfig,
		database.SetupEntClient,
		initRedis.NewRedisClient,
		utils.NewTokenSessionManager,
		auth.AuthActionSet,
		middleware.NewAuthMiddleware,
		wire.Struct(new(AppDependencies), "*"),
	)
	return nil, nil
}

// InitializeApp is the exported function you call from main
func InitializeApp() (*AppDependencies, error) {
	return buildApp()
}
