package actions

import (
	"context"
	"net/http"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetInfluencer struct {
	entClient *ent.Client
}

func NewGetInfluencer(entClient *ent.Client) *GetInfluencer {
	return &GetInfluencer{entClient: entClient}
}

func (a *GetInfluencer) Handle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "Invalid influencer ID")
		return
	}

	influencer, err := a.entClient.Influencer.Get(context.Background(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "INFLUENCER_NOT_FOUND", "Influencer not found")
		return
	}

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

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Influencer fetched successfully",
		"data":    response,
	})
}
