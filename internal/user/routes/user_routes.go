package routes

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
	actionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/user/registry"
	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes registers user routes
func RegisterUserRoutes(router *gin.RouterGroup, actions *actionRegistry.UserActions, authMiddleware *middleware.AuthMiddleware) {
	userRoutes := router.Group("/users")
	{
		userRoutes.GET("/me", authMiddleware.Auth(), actions.GetCurrentUser.Handler())
		userRoutes.GET("/:id", authMiddleware.Auth(), actions.GetUserByID.Handler())
		userRoutes.POST("/", authMiddleware.Auth(), actions.CreateUser.Handler())
	}
}
