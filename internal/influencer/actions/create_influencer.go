package actions

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
)

type CreateInfluencer struct {
	entClient *ent.Client
}

func NewCreateInfluencer(entClient *ent.Client) *CreateInfluencer {
	return &CreateInfluencer{
		entClient: entClient,
	}
}

func (a *CreateInfluencer) Handle(c *gin.Context) {
	var req dto.CreateInfluencerRequest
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

	// Create influencer
	influencer, err := a.entClient.Influencer.
		Create().
		SetCampaignID(req.CampaignID).
		SetName(req.Name).
		SetEmail(req.Email).
		SetPhone(req.Phone).
		SetInstagramHandle(req.InstagramHandle).
		SetAddress(req.Address).
		SetCity(req.City).
		SetState(req.State).
		SetPincode(req.Pincode).
		SetPaymentAmount(req.PaymentAmount).
		SetUpiID(req.UPIID).
		Save(context.Background())

	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INFLUENCER_CREATION_FAILED", "Failed to create influencer")
		return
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

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Influencer created successfully",
		"data":    response,
	})
}
