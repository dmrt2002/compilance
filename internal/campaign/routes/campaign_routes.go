package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign/registry"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/middleware"
)

func RegisterCampaignRoutes(router *gin.RouterGroup, actions *registry.CampaignActions, authMiddleware *middleware.AuthMiddleware) {
	campaigns := router.Group("/campaigns")
	{
		campaigns.Use(authMiddleware.Auth())
		
		campaigns.POST("", actions.CreateCampaign.Handle)
		campaigns.GET("", actions.GetCampaigns.Handle)
	}
}
