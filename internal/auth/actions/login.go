package actions

import (
	"context"
	"net/http"
	"strings"

	"github.com/ZethicTech/bank-backend-base/internal/auth/dto"
	authsvc "github.com/ZethicTech/bank-backend-base/internal/auth/services"
	"github.com/ZethicTech/bank-backend-base/internal/auth/utils"
	"github.com/ZethicTech/bank-backend-base/internal/config"
	userActions "github.com/ZethicTech/bank-backend-base/internal/user/actions"
	"github.com/ZethicTech/bank-backend-base/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginAction struct {
	GetUserByEmailAction             *userActions.GetUserByEmailAction
	GetUserByEmailWithPasswordAction *userActions.GetUserByEmailWithPasswordAction
	AuthService                      *authsvc.AuthService
	Config                           *config.Config
}

func NewLoginAction(
	getUserByEmailAction *userActions.GetUserByEmailAction,
	getUserByEmailWithPasswordAction *userActions.GetUserByEmailWithPasswordAction,
	authService *authsvc.AuthService,
	cfg *config.Config,
) *LoginAction {
	return &LoginAction{
		GetUserByEmailAction:             getUserByEmailAction,
		GetUserByEmailWithPasswordAction: getUserByEmailWithPasswordAction,
		AuthService:                      authService,
		Config:                           cfg,
	}
}

func (a *LoginAction) Run(ctx context.Context, input *dto.LoginRequest, c *gin.Context) {
	// Get user by email
	userOutput, err := a.GetUserByEmailAction.Run(ctx, userActions.GetUserByEmailInput{Email: input.Email})
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}

	// Get the full user entity for password verification
	user, err := a.GetUserByEmailWithPasswordAction.Run(ctx, userActions.GetUserByEmailWithPasswordInput{Email: input.Email})
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}

	// Check if user is active
	if user.Status != "active" {
		response.Error(c, http.StatusUnauthorized, "USER_INACTIVE", "User account is inactive")
		return
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}

	// Detect device type and platform
	userAgent := c.Request.UserAgent()
	deviceType := "desktop"
	if strings.Contains(strings.ToLower(userAgent), "mobile") {
		deviceType = "mobile"
	}

	platform := "unknown"
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "windows"):
		platform = "windows"
	case strings.Contains(ua, "mac"):
		platform = "macos"
	case strings.Contains(ua, "linux"):
		platform = "linux"
	case strings.Contains(ua, "android"):
		platform = "android"
	case strings.Contains(ua, "ios"), strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"):
		platform = "ios"
	}

	// Create session
	sessionID := user.ID
	sessionDetails := utils.SessionDetails{
		EmployeeID: user.ID.String(), // Using user ID instead of employee ID
		UserAgent:  userAgent,
		IPAddress:  c.ClientIP(),
		DeviceType: deviceType,
		Platform:   platform,
	}

	token, err := a.AuthService.GetSessionManager().GenerateSessionToken(ctx, sessionID, sessionDetails)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "SESSION_ERROR", "Failed to create session")
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		MaxAge:   1800,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
	})

	response.JSON(c, http.StatusOK, gin.H{
		"message": "Login successful",
		"user": gin.H{
			"id":    userOutput.ID,
			"name":  userOutput.Name,
			"email": userOutput.Email,
			"role":  userOutput.Role,
		},
	})
}

func (a *LoginAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, exists := c.Get("validatedBody")
		if !exists {
			c.JSON(http.StatusBadRequest, gin.H{"error": "validated body not found"})
			return
		}

		input, ok := v.(dto.LoginRequest)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid validated body type"})
			return
		}

		a.Run(c.Request.Context(), &input, c)
	}
}
