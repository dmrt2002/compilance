package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
)

func SetupMiddlewares(router *gin.Engine) *gin.Engine {
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Timeout(10 * time.Second))
	router.Use(middleware.RateLimiterMiddleware())
	router.Use(middleware.SecurityHeaders())

	return router
}
