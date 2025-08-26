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

type Copywriter struct {
	cfg *config.Config
	llm *llm.Client
}

func NewCopywriter(cfg *config.Config) *Copywriter {
	return &Copywriter{cfg: cfg, llm: llm.NewClient(cfg)}
}

func (a *Copywriter) Run(ctx context.Context, req dto.CopywriterRequest) (dto.CopywriterResponse, error) {
	tones := req.Tones
	if len(tones) == 0 {
		tones = []string{"professional", "funny", "urgent"}
	}
	if req.Variants <= 0 {
		req.Variants = 3
	}
	prompt := fmt.Sprintf("Generate %d short marketing copy variations for: %q. Tones: %s. Return as numbered list only.", req.Variants, req.Topic, strings.Join(tones, ", "))
	res, err := a.llm.Generate(ctx, llm.GenerateParams{Prompt: prompt})
	if err != nil {
		return dto.CopywriterResponse{}, err
	}
	lines := splitLines(res.Text)
	return dto.CopywriterResponse{Variations: lines, Scores: nil}, nil
}

func (a *Copywriter) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.CopywriterRequest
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
