package campaign

import (
	"github.com/google/wire"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign/registry"
)

var CampaignActionSet = wire.NewSet(
	registry.NewCampaignActions,
)
