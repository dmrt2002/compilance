package actions

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
)

type CreateCampaign struct {
	entClient *ent.Client
}

func NewCreateCampaign(entClient *ent.Client) *CreateCampaign {
	return &CreateCampaign{
		entClient: entClient,
	}
}

func (a *CreateCampaign) Handle(c *gin.Context) {
	var req dto.CreateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request data")
		return
	}

	// Get organization ID from context (set by auth middleware)
	orgIDStr := c.GetString("organization_id")
	if orgIDStr == "" {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Organization ID not found in context")
		return
	}

	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ORG_ID", "Invalid organization ID")
		return
	}

	// Create campaign
	campaign, err := a.entClient.Campaign.
		Create().
		SetOrganizationID(orgID).
		SetName(req.Name).
		SetDescription(req.Description).
		SetBrief(req.Brief).
		SetDeliverables(req.Deliverables).
		SetKeyMessages(req.KeyMessages).
		SetStartDate(req.StartDate).
		SetEndDate(req.EndDate).
		SetBudget(req.Budget).
		SetCurrency(req.Currency).
		Save(context.Background())

	if err != nil {
		response.Error(c, http.StatusInternalServerError, "CAMPAIGN_CREATION_FAILED", "Failed to create campaign")
		return
	}

	// Convert to response DTO
	response := dto.CampaignResponse{
		ID:             campaign.ID,
		OrganizationID: campaign.OrganizationID,
		Name:           campaign.Name,
		Description:    campaign.Description,
		Brief:          campaign.Brief,
		Deliverables:   campaign.Deliverables,
		KeyMessages:    campaign.KeyMessages,
		Status:         string(campaign.Status),
		StartDate:      campaign.StartDate,
		EndDate:        campaign.EndDate,
		Budget:         campaign.Budget,
		Currency:       campaign.Currency,
		CreatedAt:      campaign.CreatedAt,
		UpdatedAt:      campaign.UpdatedAt,
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Campaign created successfully",
		"data":    response,
	})
}
