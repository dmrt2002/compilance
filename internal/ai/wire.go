package ai

import (
	"github.com/google/wire"

	"github.com/ZethicTech/micro-influencer-manager/internal/ai/registry"
)

var ActionSet = wire.NewSet(
	registry.NewAIActions,
)
