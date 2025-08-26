package routes

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/auth/dto"
	actionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/auth/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
	"github.com/ZethicTech/micro-influencer-manager/pkg/validation"
	"github.com/gin-gonic/gin"
)

// RegisterAuthRoutes registers authentication routes
func RegisterAuthRoutes(router *gin.RouterGroup, actions *actionRegistry.AuthActions, authMiddleware *middleware.AuthMiddleware) {
	v := validation.New()
	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", validation.ValidateRequest[dto.RegisterRequest](v), actions.Register.Handler())
		authRoutes.POST("/login", validation.ValidateRequest[dto.LoginRequest](v), actions.Login.Handler())
		authRoutes.GET("/logout", authMiddleware.Auth(), actions.Logout.Handler())

		// OAuth
		authRoutes.GET("/google", actions.GoogleStart.Handler())
		authRoutes.GET("/google/callback", actions.GoogleCallback.Handler())
		authRoutes.GET("/instagram", actions.InstagramStart.Handler())
		authRoutes.GET("/instagram/callback", actions.InstagramCallback.Handler())
	}
}
