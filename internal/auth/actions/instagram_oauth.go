package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/ZethicTech/micro-influencer-manager/internal/auth/utils"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	userActions "github.com/ZethicTech/micro-influencer-manager/internal/user/actions"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InstagramOAuthStart struct {
	Config *config.Config
}

type InstagramOAuthCallback struct {
	Config         *config.Config
	GetUserByEmail *userActions.GetUserByEmailAction
	CreateUser     *userActions.CreateUserAction
	SessionManager *utils.TokenSessionManager
}

func NewInstagramOAuthStart(cfg *config.Config) *InstagramOAuthStart {
	return &InstagramOAuthStart{Config: cfg}
}
func NewInstagramOAuthCallback(cfg *config.Config, get *userActions.GetUserByEmailAction, create *userActions.CreateUserAction, sm *utils.TokenSessionManager) *InstagramOAuthCallback {
	return &InstagramOAuthCallback{Config: cfg, GetUserByEmail: get, CreateUser: create, SessionManager: sm}
}

func (a *InstagramOAuthStart) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		q := url.Values{}
		q.Set("client_id", a.Config.OAuth.Instagram.ClientID)
		q.Set("redirect_uri", a.Config.OAuth.Instagram.RedirectURL)
		q.Set("scope", "user_profile")
		q.Set("response_type", "code")
		c.Redirect(http.StatusFound, "https://api.instagram.com/oauth/authorize?"+q.Encode())
	}
}

// Instagram Basic Display: code -> short-lived access token -> user info (id, username, account type)
// Note: Instagram doesn't return email via Basic Display; we'll synthesize a placeholder email.
func (a *InstagramOAuthCallback) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			response.Error(c, http.StatusBadRequest, "INVALID_OAUTH", "Missing code")
			return
		}

		// Exchange code for token
		form := url.Values{}
		form.Set("client_id", a.Config.OAuth.Instagram.ClientID)
		form.Set("client_secret", a.Config.OAuth.Instagram.ClientSecret)
		form.Set("grant_type", "authorization_code")
		form.Set("redirect_uri", a.Config.OAuth.Instagram.RedirectURL)
		form.Set("code", code)

		req, _ := http.NewRequest(http.MethodPost, "https://api.instagram.com/oauth/access_token", bytes.NewBufferString(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode >= 400 {
			response.Error(c, http.StatusBadGateway, "TOKEN_EXCHANGE_FAILED", "Failed to exchange code")
			return
		}
		defer resp.Body.Close()
		var token struct {
			AccessToken string `json:"access_token"`
			UserID      string `json:"user_id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&token); err != nil || token.AccessToken == "" {
			response.Error(c, http.StatusBadGateway, "TOKEN_PARSE_FAILED", "Failed to parse token response")
			return
		}

		// Fetch user info
		uResp, err := http.Get("https://graph.instagram.com/me?fields=id,username,account_type&access_token=" + url.QueryEscape(token.AccessToken))
		if err != nil || uResp.StatusCode >= 400 {
			response.Error(c, http.StatusBadGateway, "USERINFO_FAILED", "Failed to fetch IG user info")
			return
		}
		defer uResp.Body.Close()
		var info struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			AccountType string `json:"account_type"`
		}
		if err := json.NewDecoder(uResp.Body).Decode(&info); err != nil || info.ID == "" {
			response.Error(c, http.StatusBadGateway, "USERINFO_PARSE_FAILED", "Failed to parse IG user info")
			return
		}

		// Synthesize email since IG Basic Display doesn't return one
		email := info.Username + "@instagram.local"
		name := info.Username

		ctx := context.Background()
		_, err = a.GetUserByEmail.Run(ctx, userActions.GetUserByEmailInput{Email: email})
		if err != nil {
			_, createErr := a.CreateUser.Run(ctx, userActions.CreateUserInput{Name: name, Email: email, Password: "oauth_placeholder"})
			if createErr != nil {
				response.Error(c, http.StatusInternalServerError, "USER_CREATE_FAILED", "Could not create user")
				return
			}
		}

		u, _ := a.GetUserByEmail.Run(ctx, userActions.GetUserByEmailInput{Email: email})
		userUUID, err := uuid.Parse(u.ID)
		if err == nil {
			_, _ = a.SessionManager.GenerateSessionToken(ctx, userUUID, utils.SessionDetails{
				EmployeeID: u.ID,
				UserAgent:  c.Request.UserAgent(),
				IPAddress:  c.ClientIP(),
				DeviceType: "web",
				Platform:   "instagram_oauth",
			})
		}

		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "oauth_provider",
			Value:    "instagram",
			Path:     "/",
			MaxAge:   int((30 * time.Minute).Seconds()),
			Secure:   true,
			HttpOnly: false,
			SameSite: http.SameSiteNoneMode,
		})

		response.JSON(c, http.StatusOK, gin.H{"message": "Instagram sign-in successful", "user": gin.H{"id": u.ID, "name": u.Name, "email": u.Email}})
	}
}
