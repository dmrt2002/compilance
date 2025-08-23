//go:build wireinject
// +build wireinject

package auth

import (
	"github.com/google/wire"

	"github.com/ZethicTech/bank-backend-base/internal/auth/actions"
	"github.com/ZethicTech/bank-backend-base/internal/auth/registry"
	authsvc "github.com/ZethicTech/bank-backend-base/internal/auth/services"
	uactions "github.com/ZethicTech/bank-backend-base/internal/user/actions"
	userRegistry "github.com/ZethicTech/bank-backend-base/internal/user/registry"
)

var AuthActionSet = wire.NewSet(
	authsvc.NewAuthService,
	actions.NewLogoutAction,
	actions.NewLoginAction,
	actions.NewRegisterAction,
	registry.NewAuthActions,
	uactions.NewGetUserByEmailAction,
	uactions.NewGetUserByEmailWithPasswordAction,
	uactions.NewCreateUserAction,
	uactions.NewGetUserByIDAction,
	uactions.NewGetCurrentUserAction,
	userRegistry.NewUserActions,
)
