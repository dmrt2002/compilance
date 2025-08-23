//go:build wireinject
// +build wireinject

package user

import (
	"github.com/google/wire"

	"github.com/ZethicTech/bank-backend-base/internal/user/actions"
	"github.com/ZethicTech/bank-backend-base/internal/user/registry"
)

var UserActionSet = wire.NewSet(
	actions.NewGetUserByEmailAction,
	actions.NewGetUserByEmailWithPasswordAction,
	actions.NewCreateUserAction,
	actions.NewGetUserByIDAction,
	actions.NewGetCurrentUserAction,
	registry.NewUserActions,
)
