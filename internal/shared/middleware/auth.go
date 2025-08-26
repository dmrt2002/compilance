// internal/auth/middleware/auth.go
package middleware

import (
	"net/http"

	"github.com/ZethicTech/micro-influencer-manager/internal/auth/utils"
	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	SessionManager *utils.TokenSessionManager
}

func NewAuthMiddleware(sm *utils.TokenSessionManager) *AuthMiddleware {
	return &AuthMiddleware{
		SessionManager: sm,
	}
}

func (am *AuthMiddleware) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionToken, err := c.Cookie("session_token")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session token not found"})
			return
		}

		userAgent := c.GetHeader("User-Agent")
		ipAddress := c.ClientIP()

		session, err := am.SessionManager.VerifySessionToken(c.Request.Context(), sessionToken, userAgent, ipAddress)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		// Set session ID and user ID in context
		c.Set("session_id", session.SessionID)
		c.Set("UserID", session.EmployeeID) // EmployeeID field now contains the user ID
		c.Next()
	}
}
