package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ZethicTech/micro-influencer-manager/internal/di"
)

// SetupRouter configures the Gin router with all routes and middleware
func SetupRouter(app *di.AppDependencies) *gin.Engine {
	// Set Gin mode
	if app.Config.Server.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Initialize router
	router := gin.New()

	SetupMiddlewares(router)

	// Register all API routes
	RegisterRoutes(router, app)

	return router
}
