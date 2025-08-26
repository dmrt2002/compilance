package actions

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ZethicTech/micro-influencer-manager/internal/ai/dto"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/pkg/llm"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
)

type QA struct {
	cfg *config.Config
	llm *llm.Client
}

func NewQA(cfg *config.Config) *QA { return &QA{cfg: cfg, llm: llm.NewClient(cfg)} }

func (a *QA) Run(ctx context.Context, req dto.QARequest) (dto.QAResponse, error) {
	prompt := fmt.Sprintf("You answer questions using the provided context. Provide an answer and if possible cite sources as URLs.\nContext:\n%s\nQuestion: %s", req.Context, req.Question)
	res, err := a.llm.Generate(ctx, llm.GenerateParams{Prompt: prompt})
	if err != nil {
		return dto.QAResponse{}, err
	}
	return dto.QAResponse{Answer: res.Text, Citations: nil}, nil
}

func (a *QA) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.QARequest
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
