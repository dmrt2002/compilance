package registry

import (
	"github.com/ZethicTech/bank-backend-base/internal/auth/actions"
)

type AuthActions struct {
	Logout   *actions.LogoutAction
	Login    *actions.LoginAction
	Register *actions.RegisterAction
}

func NewAuthActions(
	logout *actions.LogoutAction,
	login *actions.LoginAction,
	register *actions.RegisterAction,
) *AuthActions {
	return &AuthActions{
		Logout:   logout,
		Login:    login,
		Register: register,
	}
}
