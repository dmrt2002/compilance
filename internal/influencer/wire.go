package influencer

import (
	"github.com/google/wire"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/registry"
)

var InfluencerActionSet = wire.NewSet(
	registry.NewInfluencerActions,
)
