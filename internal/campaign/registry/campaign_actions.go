package registry

import (
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign/actions"
)

type CampaignActions struct {
	CreateCampaign *actions.CreateCampaign
	GetCampaigns   *actions.GetCampaigns
}

func NewCampaignActions(entClient *ent.Client) *CampaignActions {
	return &CampaignActions{
		CreateCampaign: actions.NewCreateCampaign(entClient),
		GetCampaigns:   actions.NewGetCampaigns(entClient),
	}
}
