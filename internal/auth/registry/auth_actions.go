package registry

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/auth/actions"
)

type AuthActions struct {
	Logout            *actions.LogoutAction
	Login             *actions.LoginAction
	Register          *actions.RegisterAction
	GoogleStart       *actions.GoogleOAuthStart
	GoogleCallback    *actions.GoogleOAuthCallback
	InstagramStart    *actions.InstagramOAuthStart
	InstagramCallback *actions.InstagramOAuthCallback
}

func NewAuthActions(
	logout *actions.LogoutAction,
	login *actions.LoginAction,
	register *actions.RegisterAction,
	googleStart *actions.GoogleOAuthStart,
	googleCallback *actions.GoogleOAuthCallback,
	instagramStart *actions.InstagramOAuthStart,
	instagramCallback *actions.InstagramOAuthCallback,
) *AuthActions {
	return &AuthActions{
		Logout:            logout,
		Login:             login,
		Register:          register,
		GoogleStart:       googleStart,
		GoogleCallback:    googleCallback,
		InstagramStart:    instagramStart,
		InstagramCallback: instagramCallback,
	}
}
