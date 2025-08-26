package actions

import (
	"context"
	"net/http"

	"github.com/ZethicTech/micro-influencer-manager/internal/auth/utils"
	shareddto "github.com/ZethicTech/micro-influencer-manager/internal/shared/dto"
	"github.com/gin-gonic/gin"
)

type LogoutAction struct {
	taskType       string
	sessionManager *utils.TokenSessionManager
}

func NewLogoutAction(sessionManager *utils.TokenSessionManager) *LogoutAction {
	return &LogoutAction{
		taskType:       "user:logout",
		sessionManager: sessionManager,
	}
}

func (a *LogoutAction) Run(ctx context.Context) any {
	a.sessionManager.Logout(ctx)
	response := shareddto.APIResponse{
		Message: "User logged out successfully",
	}
	return response
}

// HTTP adapter
func (a *LogoutAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get session_id from Gin context
		sessionIDVal, exists := c.Get("session_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "session ID not found in context"})
			return
		}

		sessionID, ok := sessionIDVal.(string)
		if !ok || sessionID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session ID format"})
			return
		}

		// Inject into context.Context
		ctx := context.WithValue(c.Request.Context(), "session_id", sessionID)

		out := a.Run(ctx)
		c.JSON(http.StatusOK, out)
	}
}
