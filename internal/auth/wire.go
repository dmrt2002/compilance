//go:build wireinject
// +build wireinject

package auth

import (
	"github.com/google/wire"

	"github.com/ZethicTech/micro-influencer-manager/internal/auth/actions"
	"github.com/ZethicTech/micro-influencer-manager/internal/auth/registry"
	uactions "github.com/ZethicTech/micro-influencer-manager/internal/user/actions"
	userRegistry "github.com/ZethicTech/micro-influencer-manager/internal/user/registry"
)

var AuthActionSet = wire.NewSet(
	actions.NewLogoutAction,
	actions.NewLoginAction,
	actions.NewRegisterAction,
	actions.NewGoogleOAuthStart,
	actions.NewGoogleOAuthCallback,
	actions.NewInstagramOAuthStart,
	actions.NewInstagramOAuthCallback,
	registry.NewAuthActions,
	uactions.NewGetUserByEmailAction,
	uactions.NewGetUserByEmailWithPasswordAction,
	uactions.NewCreateUserAction,
	uactions.NewGetUserByIDAction,
	uactions.NewGetCurrentUserAction,
	userRegistry.NewUserActions,
)
