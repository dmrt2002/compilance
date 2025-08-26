package registry

import (
	"github.com/ZethicTech/micro-influencer-manager/internal/ai/actions"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
)

type AIActions struct {
	Copywriter  *actions.Copywriter
	Blog        *actions.Blog
	ImagePrompt *actions.ImagePrompt
	Slides      *actions.Slides
	QA          *actions.QA
}

func NewAIActions(cfg *config.Config) *AIActions {
	return &AIActions{
		Copywriter:  actions.NewCopywriter(cfg),
		Blog:        actions.NewBlog(cfg),
		ImagePrompt: actions.NewImagePrompt(cfg),
		Slides:      actions.NewSlides(cfg),
		QA:          actions.NewQA(cfg),
	}
}
