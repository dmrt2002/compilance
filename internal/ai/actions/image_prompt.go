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

type ImagePrompt struct {
	cfg *config.Config
	llm *llm.Client
}

func NewImagePrompt(cfg *config.Config) *ImagePrompt {
	return &ImagePrompt{cfg: cfg, llm: llm.NewClient(cfg)}
}

func (a *ImagePrompt) Run(ctx context.Context, req dto.ImagePromptRequest) (dto.ImagePromptResponse, error) {
	styles := req.Styles
	if len(styles) == 0 {
		styles = []string{"cartoon", "realistic", "cyberpunk"}
	}
	prompt := fmt.Sprintf("Refine the following idea into detailed prompts for image generation. Idea: %q. Styles: %s. Output as 3-5 bullet items.", req.Idea, strings.Join(styles, ", "))
	res, err := a.llm.Generate(ctx, llm.GenerateParams{Prompt: prompt})
	if err != nil {
		return dto.ImagePromptResponse{}, err
	}
	return dto.ImagePromptResponse{Prompts: splitLines(res.Text)}, nil
}

func (a *ImagePrompt) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ImagePromptRequest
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
