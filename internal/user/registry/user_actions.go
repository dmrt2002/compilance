package registry

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/user/actions"
)

type UserActions struct {
	GetUserByEmail             *actions.GetUserByEmailAction
	GetUserByEmailWithPassword *actions.GetUserByEmailWithPasswordAction
	CreateUser                 *actions.CreateUserAction
	GetUserByID                *actions.GetUserByIDAction
	GetCurrentUser             *actions.GetCurrentUserAction
}

func NewUserActions(
	getUserByEmail *actions.GetUserByEmailAction,
	getUserByEmailWithPassword *actions.GetUserByEmailWithPasswordAction,
	createUser *actions.CreateUserAction,
	getUserByID *actions.GetUserByIDAction,
	getCurrentUser *actions.GetCurrentUserAction,
) *UserActions {
	return &UserActions{
		GetUserByEmail:             getUserByEmail,
		GetUserByEmailWithPassword: getUserByEmailWithPassword,
		CreateUser:                 createUser,
		GetUserByID:                getUserByID,
		GetCurrentUser:             getCurrentUser,
	}
}
