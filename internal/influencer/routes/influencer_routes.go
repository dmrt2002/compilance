package routes

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterInfluencerRoutes(router *gin.RouterGroup, actions *registry.InfluencerActions, authMiddleware *middleware.AuthMiddleware) {
	influencers := router.Group("/influencers")
	{
		influencers.Use(authMiddleware.Auth())

		influencers.GET("", actions.ListInfluencers.Handle)
		influencers.GET("/:id", actions.GetInfluencer.Handle)
		influencers.POST("", actions.CreateInfluencer.Handle)
		influencers.PUT("/:id", actions.UpdateInfluencer.Handle)
		influencers.POST("/bulk-import", actions.BulkImportInfluencers.Handle)
		influencers.POST("/bulk-invite", actions.BulkInviteInfluencers.Handle)
	}
}
