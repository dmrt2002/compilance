
read -p "Enter module/feature name: " module
if [ -z "$module" ]; then
    echo -e "\033[1;31mError: Module name is required.\033[0m"
    exit 1
fi

ModuleName=$(echo "$module" | sed -E 's/(^|_)([a-z])/\U\2/g')
modpath=$(head -n 1 go.mod | awk '{print $2}')

jobfile="${module}_job.go"
midfile="${module}_middleware.go"
servicefile="${module}_service.go"
repositoryfile="${module}_repository.go"
routesfile="${module}_routes.go"
handlerfile="${module}_handler.go"
dtofile="${module}_dto.go"

echo -e "\033[1;34m=== Creating module '$module' with base setup ===\033[0m"

mkdir -p internal/"$module"/{handlers,services,repositories,routes,jobs,middlewares,cron,dto}

# Repository
cat <<EOF > internal/$module/repositories/$repositoryfile
package repositories

import (
	"context"

	"github.com/rs/zerolog"
	"${modpath}/pkg/logger"
)

type ${ModuleName}Repository struct {
	log zerolog.Logger
}

func New${ModuleName}Repository() *${ModuleName}Repository {
	return &${ModuleName}Repository{
		log: logger.GetLogger("${ModuleName}Repository"),
	}
}

func (r *${ModuleName}Repository) SampleRepoMethod(ctx context.Context) string {
	r.log.Info().Msg("SampleRepoMethod called")
	return "Data from $module repository"
}
EOF

# Service
cat <<EOF > internal/$module/services/$servicefile
package services

import (
	"context"

	"github.com/rs/zerolog"
	"${modpath}/pkg/logger"
	"${modpath}/internal/${module}/repositories"
)

type ${ModuleName}Service struct {
	repo *repositories.${ModuleName}Repository
	log  zerolog.Logger
}

func New${ModuleName}Service(repo *repositories.${ModuleName}Repository) *${ModuleName}Service {
	return &${ModuleName}Service{
		repo: repo,
		log:  logger.GetLogger("${ModuleName}Service"),
	}
}

func (s *${ModuleName}Service) SampleServiceMethod(ctx context.Context) string {
	s.log.Info().Msg("SampleServiceMethod called")
	return "Service calls -> " + s.repo.SampleRepoMethod(ctx)
}
EOF

# Handler
cat <<EOF > internal/$module/handlers/$handlerfile
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"${modpath}/pkg/logger"
	"${modpath}/internal/${module}/services"
)

type ${ModuleName}Handler struct {
	service *services.${ModuleName}Service
	log     zerolog.Logger
}

func New${ModuleName}Handler(service *services.${ModuleName}Service) *${ModuleName}Handler {
	return &${ModuleName}Handler{
		service: service,
		log:     logger.GetLogger("${ModuleName}Handler"),
	}
}

func (h *${ModuleName}Handler) SampleHandler(c *gin.Context) {
	h.log.Info().Msg("SampleHandler triggered")
	data := h.service.SampleServiceMethod(c.Request.Context())
	c.String(http.StatusOK, "Handler calls -> %s", data)
}
EOF

# Routes
cat <<EOF > internal/$module/routes/$routesfile
package routes

import (
	"github.com/gin-gonic/gin"
	"${modpath}/internal/${module}/handlers"
	"${modpath}/internal/${module}/services"
	"${modpath}/internal/${module}/repositories"
)

func Register${ModuleName}Routes(router *gin.RouterGroup) {
	repo := repositories.New${ModuleName}Repository()
	service := services.New${ModuleName}Service(repo)
	handler := handlers.New${ModuleName}Handler(service)

	group := router.Group("/${module}")
	{
		group.GET("", handler.SampleHandler)
	}
}
EOF

# Job
cat <<EOF > internal/$module/jobs/$jobfile
package jobs

import (
	"context"
	"fmt"

	"${modpath}/pkg/logger"
)

var log = logger.GetLogger("${ModuleName}Job")

func ${ModuleName}Job(ctx context.Context) {
	log.Info().Msg("Running ${module} job")
	fmt.Println("[JOB] Running ${module} job")
}
EOF

# Middleware
cat <<EOF > internal/$module/middlewares/$midfile
package middlewares

import (
	"time"

	"github.com/gin-gonic/gin"
	"${modpath}/pkg/logger"
)

var log = logger.GetLogger("${ModuleName}Middleware")

func ${ModuleName}Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Info().
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Dur("duration", duration).
			Msg("Request completed")
	}
}
EOF

# Cron
cat <<EOF > internal/$module/cron/cron.go
package cron

import (
	"context"

	"github.com/robfig/cron/v3"
	"${modpath}/internal/${module}/jobs"

	"${modpath}/pkg/logger"
)

var log = logger.GetLogger("${ModuleName}Cron")

func Start${ModuleName}Cron() *cron.Cron {
	log.Info().Msg("Starting ${module} cron")
	c := cron.New()
	c.AddFunc("@every 1h", func() {
		log.Info().Msg("Triggering ${module} cron job")
		jobs.${ModuleName}Job(context.Background())
	})
	c.Start()
	return c
}
EOF

# DTO
cat <<EOF > internal/$module/dto/$dtofile
package dto
EOF

echo -e "\033[1;32m=== Module '$module' scaffolded successfully with logger support ===\033[0m"
