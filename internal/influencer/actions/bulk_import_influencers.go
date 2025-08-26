package actions

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
)

type BulkImportInfluencers struct {
	entClient *ent.Client
}

func NewBulkImportInfluencers(entClient *ent.Client) *BulkImportInfluencers {
	return &BulkImportInfluencers{
		entClient: entClient,
	}
}

func (a *BulkImportInfluencers) Handle(c *gin.Context) {
	var req dto.BulkImportInfluencersRequest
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

	// Start a transaction
	tx, err := a.entClient.Tx(context.Background())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "TRANSACTION_FAILED", "Failed to start transaction")
		return
	}

	var createdInfluencers []dto.InfluencerResponse
	var errors []string

	for _, influencerReq := range req.Influencers {
		// Create influencer
		influencer, err := tx.Influencer.
			Create().
			SetCampaignID(req.CampaignID).
			SetName(influencerReq.Name).
			SetEmail(influencerReq.Email).
			SetPhone(influencerReq.Phone).
			SetInstagramHandle(influencerReq.InstagramHandle).
			SetAddress(influencerReq.Address).
			SetCity(influencerReq.City).
			SetState(influencerReq.State).
			SetPincode(influencerReq.Pincode).
			SetPaymentAmount(influencerReq.PaymentAmount).
			SetUpiID(influencerReq.UPIID).
			Save(context.Background())

		if err != nil {
			errors = append(errors, "Failed to create influencer "+influencerReq.Name+": "+err.Error())
			continue
		}

		// Convert to response DTO
		response := dto.InfluencerResponse{
			ID:                    influencer.ID,
			CampaignID:            influencer.CampaignID,
			Name:                  influencer.Name,
			Email:                 influencer.Email,
			Phone:                 influencer.Phone,
			InstagramHandle:       influencer.InstagramHandle,
			Address:               influencer.Address,
			City:                  influencer.City,
			State:                 influencer.State,
			Pincode:               influencer.Pincode,
			Status:                string(influencer.Status),
			PaymentAmount:         influencer.PaymentAmount,
			PaymentStatus:         string(influencer.PaymentStatus),
			UPIID:                 influencer.UpiID,
			ProductTrackingNumber: influencer.ProductTrackingNumber,
			ContentDraftLink:      influencer.ContentDraftLink,
			LivePostLink:          influencer.LivePostLink,
			LikesCount:            influencer.LikesCount,
			CommentsCount:         influencer.CommentsCount,
			ProductSentDate:       influencer.ProductSentDate,
			ContentSubmittedDate:  influencer.ContentSubmittedDate,
			ContentApprovedDate:   influencer.ContentApprovedDate,
			ContentLiveDate:       influencer.ContentLiveDate,
			PaymentDate:           influencer.PaymentDate,
			CreatedAt:             influencer.CreatedAt,
			UpdatedAt:             influencer.UpdatedAt,
		}
		createdInfluencers = append(createdInfluencers, response)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		response.Error(c, http.StatusInternalServerError, "COMMIT_FAILED", "Failed to commit transaction")
		return
	}

	response := map[string]interface{}{
		"created_count": len(createdInfluencers),
		"total_count":   len(req.Influencers),
		"influencers":   createdInfluencers,
		"errors":        errors,
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Bulk import completed",
		"data":    response,
	})
}
