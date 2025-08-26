package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ZethicTech/micro-influencer-manager/internal/auth/utils"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	userActions "github.com/ZethicTech/micro-influencer-manager/internal/user/actions"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GoogleOAuthStart struct {
	Config *config.Config
}

type GoogleOAuthCallback struct {
	Config         *config.Config
	GetUserByEmail *userActions.GetUserByEmailAction
	CreateUser     *userActions.CreateUserAction
	SessionManager *utils.TokenSessionManager
}

type googleTokenResp struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
	IDToken      string `json:"id_token"`
}

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}

func NewGoogleOAuthStart(cfg *config.Config) *GoogleOAuthStart { return &GoogleOAuthStart{Config: cfg} }
func NewGoogleOAuthCallback(cfg *config.Config, get *userActions.GetUserByEmailAction, create *userActions.CreateUserAction, sm *utils.TokenSessionManager) *GoogleOAuthCallback {
	return &GoogleOAuthCallback{Config: cfg, GetUserByEmail: get, CreateUser: create, SessionManager: sm}
}

func (a *GoogleOAuthStart) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		q := url.Values{}
		q.Set("client_id", a.Config.OAuth.Google.ClientID)
		q.Set("redirect_uri", a.Config.OAuth.Google.RedirectURL)
		q.Set("response_type", "code")
		q.Set("scope", strings.Join([]string{"openid", "email", "profile"}, " "))
		q.Set("access_type", "online")
		q.Set("prompt", "consent")
		c.Redirect(http.StatusFound, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode())
	}
}

func (a *GoogleOAuthCallback) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			response.Error(c, http.StatusBadRequest, "INVALID_OAUTH", "Missing code")
			return
		}

		// Exchange code for tokens
		form := url.Values{}
		form.Set("code", code)
		form.Set("client_id", a.Config.OAuth.Google.ClientID)
		form.Set("client_secret", a.Config.OAuth.Google.ClientSecret)
		form.Set("redirect_uri", a.Config.OAuth.Google.RedirectURL)
		form.Set("grant_type", "authorization_code")

		req, _ := http.NewRequest(http.MethodPost, "https://oauth2.googleapis.com/token", bytes.NewBufferString(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode >= 400 {
			response.Error(c, http.StatusBadGateway, "TOKEN_EXCHANGE_FAILED", "Failed to exchange code")
			return
		}
		defer resp.Body.Close()
		var token googleTokenResp
		if err := json.NewDecoder(resp.Body).Decode(&token); err != nil || token.AccessToken == "" {
			response.Error(c, http.StatusBadGateway, "TOKEN_PARSE_FAILED", "Failed to parse token response")
			return
		}

		// Fetch userinfo
		uReq, _ := http.NewRequest(http.MethodGet, "https://www.googleapis.com/oauth2/v3/userinfo", nil)
		uReq.Header.Set("Authorization", "Bearer "+token.AccessToken)
		uResp, err := http.DefaultClient.Do(uReq)
		if err != nil || uResp.StatusCode >= 400 {
			response.Error(c, http.StatusBadGateway, "USERINFO_FAILED", "Failed to fetch user info")
			return
		}
		defer uResp.Body.Close()
		var info googleUserInfo
		if err := json.NewDecoder(uResp.Body).Decode(&info); err != nil || info.Email == "" {
			response.Error(c, http.StatusBadGateway, "USERINFO_PARSE_FAILED", "Failed to parse user info")
			return
		}

		// Ensure user exists
		ctx := context.Background()
		_, err = a.GetUserByEmail.Run(ctx, userActions.GetUserByEmailInput{Email: info.Email})
		if err != nil {
			name := info.Name
			if name == "" {
				name = info.GivenName
			}
			if name == "" {
				name = strings.Split(info.Email, "@")[0]
			}
			_, createErr := a.CreateUser.Run(ctx, userActions.CreateUserInput{Name: name, Email: info.Email, Password: "oauth_placeholder"})
			if createErr != nil {
				response.Error(c, http.StatusInternalServerError, "USER_CREATE_FAILED", "Could not create user")
				return
			}
		}

		// Lookup user and create session token
		u, _ := a.GetUserByEmail.Run(ctx, userActions.GetUserByEmailInput{Email: info.Email})
		userUUID, err := uuid.Parse(u.ID)
		if err == nil {
			_, _ = a.SessionManager.GenerateSessionToken(ctx, userUUID, utils.SessionDetails{
				EmployeeID: u.ID,
				UserAgent:  c.Request.UserAgent(),
				IPAddress:  c.ClientIP(),
				DeviceType: "web",
				Platform:   "google_oauth",
			})
		}

		// Set a simple auth cookie marker (token issuance is inside session manager; adapt if you need to return token)
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "oauth_provider",
			Value:    "google",
			Path:     "/",
			MaxAge:   int((30 * time.Minute).Seconds()),
			Secure:   true,
			HttpOnly: false,
			SameSite: http.SameSiteNoneMode,
		})

		response.JSON(c, http.StatusOK, gin.H{"message": "Google sign-in successful", "user": gin.H{"id": u.ID, "name": u.Name, "email": u.Email}})
	}
}
