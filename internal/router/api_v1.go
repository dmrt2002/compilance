package router

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	authroutes "github.com/ZethicTech/bank-backend-base/internal/auth/routes"
	"github.com/ZethicTech/bank-backend-base/internal/di"
	"github.com/ZethicTech/bank-backend-base/internal/health"
	"github.com/ZethicTech/bank-backend-base/internal/shared/jobs"
	userroutes "github.com/ZethicTech/bank-backend-base/internal/user/routes"
	"github.com/ZethicTech/bank-backend-base/pkg/queue"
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
