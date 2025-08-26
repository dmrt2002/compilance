package actions

import (
	"context"
	"net/http"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/ZethicTech/micro-influencer-manager/internal/shared/jobs"
	"github.com/ZethicTech/micro-influencer-manager/pkg/queue"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
)

type BulkInviteInfluencers struct {
	entClient *ent.Client
	config    *config.Config
}

func NewBulkInviteInfluencers(entClient *ent.Client, config *config.Config) *BulkInviteInfluencers {
	return &BulkInviteInfluencers{
		entClient: entClient,
		config:    config,
	}
}

func (a *BulkInviteInfluencers) Handle(c *gin.Context) {
	var req dto.BulkInviteInfluencersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request data")
		return
	}

	// Verify campaign exists
	_, err := a.entClient.Campaign.Get(context.Background(), req.CampaignID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "CAMPAIGN_NOT_FOUND", "Campaign not found")
		return
	}

	// Create queue client
	queueClient := queue.NewAsynqClientFromConfig(a.config)
	defer queueClient.Close()

	var invitedCount int
	var errors []string

	for _, influencerID := range req.InfluencerIDs {
		// Get influencer
		influencer, err := a.entClient.Influencer.Get(context.Background(), influencerID)
		if err != nil {
			errors = append(errors, "Influencer not found: "+influencerID.String())
			continue
		}

		// Check if influencer has email
		if influencer.Email == "" {
			errors = append(errors, "Influencer "+influencer.Name+" has no email")
			continue
		}

		// Update status to invited if not already
		if influencer.Status != "invited" {
			_, err = a.entClient.Influencer.UpdateOne(influencer).
				SetStatus("invited").
				Save(context.Background())
			if err != nil {
				errors = append(errors, "Failed to update influencer "+influencer.Name+": "+err.Error())
				continue
			}
		}

		// Enqueue email task
		task, err := jobs.NewSendEmailTask(influencer.Email)
		if err != nil {
			errors = append(errors, "Failed to create email task for "+influencer.Name+": "+err.Error())
			continue
		}

		_, err = queueClient.Enqueue(task)
		if err != nil {
			errors = append(errors, "Failed to enqueue email for "+influencer.Name+": "+err.Error())
			continue
		}

		invitedCount++
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Bulk invite completed",
		"data": gin.H{
			"invited_count": invitedCount,
			"total_count":   len(req.InfluencerIDs),
			"errors":        errors,
		},
	})
}
