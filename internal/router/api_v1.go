package router

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	airoutes "github.com/ZethicTech/micro-influencer-manager/internal/ai/routes"
	authroutes "github.com/ZethicTech/micro-influencer-manager/internal/auth/routes"
	campaignroutes "github.com/ZethicTech/micro-influencer-manager/internal/campaign/routes"
	"github.com/ZethicTech/micro-influencer-manager/internal/di"
	"github.com/ZethicTech/micro-influencer-manager/internal/health"
	influencerroutes "github.com/ZethicTech/micro-influencer-manager/internal/influencer/routes"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/jobs"
	userroutes "github.com/ZethicTech/micro-influencer-manager/internal/user/routes"
	"github.com/ZethicTech/micro-influencer-manager/pkg/queue"
)

// RegisterRoutes registers all API routes
func RegisterRoutes(router *gin.Engine, app *di.AppDependencies) {
	ctx := context.Background()

	log.Println("Registering API routes...", app.DB, app.RedisClient, app.Config)

	// Health check endpoints
	router.GET("/health/liveness", gin.WrapF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		health.LivenessHandler(w)
	})))

	router.GET("/health/readiness", gin.WrapF(health.ReadinessHandler(
		func() error {
			tx, err := app.DB.Tx(ctx)
			if err != nil {
				return err
			}
			// rollback immediately to avoid DB changes
			return tx.Rollback()
		},
		func() error {
			// Example check: ping Redis
			_, err := app.RedisClient.Ping(ctx).Result()
			return err
		},
	)))

	// Group routes under /api/v1
	api := router.Group("/api/v1")

	// ✅ Register authentication routes
	authroutes.RegisterAuthRoutes(api, app.AuthActions, app.AuthMiddleware)
	userroutes.RegisterUserRoutes(api, app.UserActions, app.AuthMiddleware)

	// ✅ Register campaign routes
	campaignroutes.RegisterCampaignRoutes(api, app.CampaignActions, app.AuthMiddleware)

	// ✅ Register influencer routes
	influencerroutes.RegisterInfluencerRoutes(api, app.InfluencerActions, app.AuthMiddleware)

	// ✅ Register AI routes
	airoutes.RegisterAIRoutes(api, app.AIActions, app.AuthMiddleware)

	// ✅ Example test queue route
	api.POST("/queue/test", func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required,email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email"})
			return
		}

		asynqClient := queue.NewAsynqClientFromConfig(app.Config)
		defer asynqClient.Close()

		task, err := jobs.NewSendEmailTask(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		info, err := asynqClient.Enqueue(task)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Task enqueued",
			"queue":   info.Queue,
			"email":   req.Email,
		})
	})

	// Other API groups can also be added here
}
