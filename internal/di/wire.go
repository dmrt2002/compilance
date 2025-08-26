//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"

	"github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/ai"
	aiRegistry "github.com/ZethicTech/micro-influencer-manager/internal/ai/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/auth"
	authActionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/auth/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/auth/utils"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign"
	campaignActionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/campaign/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer"
	influencerActionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/influencer/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
	userActionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/user/registry"
	"github.com/ZethicTech/micro-influencer-manager/pkg/database"
	initRedis "github.com/ZethicTech/micro-influencer-manager/pkg/redis"
	"github.com/redis/go-redis/v9"
)

// AppDependencies contains global shared dependencies
type AppDependencies struct {
	Config            *config.Config
	DB                *generated.Client
	RedisClient       *redis.Client
	SessionManager    *utils.TokenSessionManager
	UserActions       *userActionRegistry.UserActions
	AuthActions       *authActionRegistry.AuthActions
	AIActions         *aiRegistry.AIActions
	AuthMiddleware    *middleware.AuthMiddleware
	CampaignActions   *campaignActionRegistry.CampaignActions
	InfluencerActions *influencerActionRegistry.InfluencerActions
}

// buildApp is the wire injector function (unexported)
func buildApp() (*AppDependencies, error) {
	wire.Build(
		config.LoadConfig,
		database.SetupEntClient,
		initRedis.NewRedisClient,
		utils.NewTokenSessionManager,
		ai.ActionSet,
		auth.AuthActionSet,
		campaign.CampaignActionSet,
		influencer.InfluencerActionSet,
		middleware.NewAuthMiddleware,
		wire.Struct(new(AppDependencies), "*"),
	)
	return nil, nil
}

// InitializeApp is the exported function you call from main
func InitializeApp() (*AppDependencies, error) {
	return buildApp()
}
