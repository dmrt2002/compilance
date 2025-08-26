package routes

import (
	"github.com/gin-gonic/gin"

	actionRegistry "github.com/ZethicTech/micro-influencer-manager/internal/ai/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
)

func RegisterAIRoutes(rg *gin.RouterGroup, act *actionRegistry.AIActions, auth *middleware.AuthMiddleware) {
	g := rg.Group("/ai")
	// g.Use(auth.Auth()) // enable if needed
	g.POST("/copywriter", act.Copywriter.Handler())
	g.POST("/blog", act.Blog.Handler())
	g.POST("/image-prompt", act.ImagePrompt.Handler())
	g.POST("/slides", act.Slides.Handler())
	g.POST("/qa", act.QA.Handler())
}
