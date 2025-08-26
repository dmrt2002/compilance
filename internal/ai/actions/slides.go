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

type Slides struct {
	cfg *config.Config
	llm *llm.Client
}

func NewSlides(cfg *config.Config) *Slides { return &Slides{cfg: cfg, llm: llm.NewClient(cfg)} }

func (a *Slides) Run(ctx context.Context, req dto.SlidesRequest) (dto.SlidesResponse, error) {
	if req.NumSlides <= 0 {
		req.NumSlides = 6
	}
	prompt := fmt.Sprintf("Create a slide outline with %d slides for topic %q. Provide title, 3-5 bullets, and brief speaker notes for each. Return JSON with slides array.", req.NumSlides, req.Topic)
	schema := `{"slides":[{"title":"string","bullets":["string"],"notes":"string"}]}`
	m, err := a.llm.GenerateJSONMap(ctx, llm.GenerateParams{Prompt: prompt}, schema)
	if err != nil {
		return dto.SlidesResponse{}, err
	}
	var out dto.SlidesResponse
	if arr, ok := m["slides"].([]any); ok {
		for _, it := range arr {
			mm, _ := it.(map[string]any)
			title, _ := mm["title"].(string)
			notes, _ := mm["notes"].(string)
			var bullets []string
			if b, ok := mm["bullets"].([]any); ok {
				for _, bv := range b {
					if s, ok := bv.(string); ok {
						bullets = append(bullets, s)
					}
				}
			}
			out.Slides = append(out.Slides, struct {
				Title   string   `json:"title"`
				Bullets []string `json:"bullets"`
				Notes   string   `json:"notes"`
			}{Title: title, Bullets: bullets, Notes: notes})
		}
	}
	return out, nil
}

func (a *Slides) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.SlidesRequest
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
