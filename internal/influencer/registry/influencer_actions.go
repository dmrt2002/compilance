package registry

import (
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/actions"
)

type InfluencerActions struct {
	CreateInfluencer      *actions.CreateInfluencer
	BulkImportInfluencers *actions.BulkImportInfluencers
	ListInfluencers       *actions.ListInfluencers
	GetInfluencer         *actions.GetInfluencer
	UpdateInfluencer      *actions.UpdateInfluencer
	BulkInviteInfluencers *actions.BulkInviteInfluencers
}

func NewInfluencerActions(entClient *ent.Client, config *config.Config) *InfluencerActions {
	return &InfluencerActions{
		CreateInfluencer:      actions.NewCreateInfluencer(entClient),
		BulkImportInfluencers: actions.NewBulkImportInfluencers(entClient),
		ListInfluencers:       actions.NewListInfluencers(entClient),
		GetInfluencer:         actions.NewGetInfluencer(entClient),
		UpdateInfluencer:      actions.NewUpdateInfluencer(entClient),
		BulkInviteInfluencers: actions.NewBulkInviteInfluencers(entClient, config),
	}
}
