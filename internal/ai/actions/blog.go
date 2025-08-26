package actions

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ZethicTech/micro-influencer-manager/internal/ai/dto"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/pkg/llm"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
)

type Blog struct {
	cfg *config.Config
	llm *llm.Client
}

func NewBlog(cfg *config.Config) *Blog { return &Blog{cfg: cfg, llm: llm.NewClient(cfg)} }

func (a *Blog) Run(ctx context.Context, req dto.BlogRequest) (dto.BlogResponse, error) {
	prompt := fmt.Sprintf("Write a complete blog post in markdown. Keywords: %s. Optional outline: %s.", strings.Join(req.Keywords, ", "), req.Outline)
	res, err := a.llm.Generate(ctx, llm.GenerateParams{Prompt: prompt, MaxTokens: a.cfg.LLM.MaxTokens})
	if err != nil {
		return dto.BlogResponse{}, err
	}
	return dto.BlogResponse{Markdown: res.Text, SEOScore: ""}, nil
}

func (a *Blog) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.BlogRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		out, err := a.Run(c.Request.Context(), req)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "LLM_ERROR", err.Error())
			return
		}
		response.JSON(c, http.StatusOK, out)
	}
}
