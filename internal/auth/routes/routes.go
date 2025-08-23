package routes

import (
	"github.com/ZethicTech/bank-backend-base/internal/auth/dto"
	actionRegistry "github.com/ZethicTech/bank-backend-base/internal/auth/registry"
	"github.com/ZethicTech/bank-backend-base/internal/shared/middleware"
	"github.com/ZethicTech/bank-backend-base/pkg/validation"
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
	}
}
