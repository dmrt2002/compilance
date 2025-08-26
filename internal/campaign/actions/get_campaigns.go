package actions

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/campaign"
	"github.com/ZethicTech/micro-influencer-manager/internal/campaign/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
)

type GetCampaigns struct {
	entClient *ent.Client
}

func NewGetCampaigns(entClient *ent.Client) *GetCampaigns {
	return &GetCampaigns{
		entClient: entClient,
	}
}

func (a *GetCampaigns) Handle(c *gin.Context) {
	// Get organization ID from context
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

	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Get campaigns
	campaigns, err := a.entClient.Campaign.
		Query().
		Where(campaign.OrganizationID(orgID)).
		Limit(limit).
		Offset(offset).
		Order(ent.Desc(campaign.FieldCreatedAt)).
		All(context.Background())

	if err != nil {
		response.Error(c, http.StatusInternalServerError, "FETCH_CAMPAIGNS_FAILED", "Failed to fetch campaigns")
		return
	}

	// Get total count
	total, err := a.entClient.Campaign.
		Query().
		Where(campaign.OrganizationID(orgID)).
		Count(context.Background())

	if err != nil {
		response.Error(c, http.StatusInternalServerError, "COUNT_CAMPAIGNS_FAILED", "Failed to count campaigns")
		return
	}

	// Convert to response DTOs
	var campaignResponses []dto.CampaignResponse
	for _, campaign := range campaigns {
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
		campaignResponses = append(campaignResponses, response)
	}

	response := dto.CampaignListResponse{
		Campaigns: campaignResponses,
		Total:     total,
		Page:      page,
		Limit:     limit,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Campaigns fetched successfully",
		"data":    response,
	})
}
