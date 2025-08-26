package actions

import (
	"context"
	"net/http"
	"time"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/influencer"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UpdateInfluencer struct {
	entClient *ent.Client
}

func NewUpdateInfluencer(entClient *ent.Client) *UpdateInfluencer {
	return &UpdateInfluencer{entClient: entClient}
}

func (a *UpdateInfluencer) Handle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "Invalid influencer ID")
		return
	}

	var req dto.UpdateInfluencerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request data")
		return
	}

	// Get existing influencer
	existingInfluencer, err := a.entClient.Influencer.Get(context.Background(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "INFLUENCER_NOT_FOUND", "Influencer not found")
		return
	}

	// Build update mutation
	update := a.entClient.Influencer.UpdateOne(existingInfluencer)

	if req.Name != "" {
		update.SetName(req.Name)
	}
	if req.Email != "" {
		update.SetEmail(req.Email)
	}
	if req.Phone != "" {
		update.SetPhone(req.Phone)
	}
	if req.InstagramHandle != "" {
		update.SetInstagramHandle(req.InstagramHandle)
	}
	if req.Address != "" {
		update.SetAddress(req.Address)
	}
	if req.City != "" {
		update.SetCity(req.City)
	}
	if req.State != "" {
		update.SetState(req.State)
	}
	if req.Pincode != "" {
		update.SetPincode(req.Pincode)
	}
	if req.Status != "" {
		update.SetStatus(influencer.Status(req.Status))
	}
	if req.PaymentAmount > 0 {
		update.SetPaymentAmount(req.PaymentAmount)
	}
	if req.PaymentStatus != "" {
		update.SetPaymentStatus(influencer.PaymentStatus(req.PaymentStatus))
	}
	if req.UPIID != "" {
		update.SetUpiID(req.UPIID)
	}
	if req.ProductTrackingNumber != "" {
		update.SetProductTrackingNumber(req.ProductTrackingNumber)
	}
	if req.ContentDraftLink != "" {
		update.SetContentDraftLink(req.ContentDraftLink)
	}
	if req.LivePostLink != "" {
		update.SetLivePostLink(req.LivePostLink)
	}
	if req.LikesCount > 0 {
		update.SetLikesCount(req.LikesCount)
	}
	if req.CommentsCount > 0 {
		update.SetCommentsCount(req.CommentsCount)
	}

	// Update timestamps based on status changes
	if req.Status == "product_sent" && existingInfluencer.Status != influencer.StatusProductSent {
		update.SetProductSentDate(time.Now())
	}
	if req.Status == "content_draft_submitted" && existingInfluencer.Status != influencer.StatusContentDraftSubmitted {
		update.SetContentSubmittedDate(time.Now())
	}
	if req.Status == "content_approved" && existingInfluencer.Status != influencer.StatusContentApproved {
		update.SetContentApprovedDate(time.Now())
	}
	if req.Status == "content_live" && existingInfluencer.Status != influencer.StatusContentLive {
		update.SetContentLiveDate(time.Now())
	}
	if req.PaymentStatus == "paid" && existingInfluencer.PaymentStatus != influencer.PaymentStatusPaid {
		update.SetPaymentDate(time.Now())
	}

	// Execute update
	updatedInfluencer, err := update.Save(context.Background())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "UPDATE_FAILED", "Failed to update influencer")
		return
	}

	response := dto.InfluencerResponse{
		ID:                    updatedInfluencer.ID,
		CampaignID:            updatedInfluencer.CampaignID,
		Name:                  updatedInfluencer.Name,
		Email:                 updatedInfluencer.Email,
		Phone:                 updatedInfluencer.Phone,
		InstagramHandle:       updatedInfluencer.InstagramHandle,
		Address:               updatedInfluencer.Address,
		City:                  updatedInfluencer.City,
		State:                 updatedInfluencer.State,
		Pincode:               updatedInfluencer.Pincode,
		Status:                string(updatedInfluencer.Status),
		PaymentAmount:         updatedInfluencer.PaymentAmount,
		PaymentStatus:         string(updatedInfluencer.PaymentStatus),
		UPIID:                 updatedInfluencer.UpiID,
		ProductTrackingNumber: updatedInfluencer.ProductTrackingNumber,
		ContentDraftLink:      updatedInfluencer.ContentDraftLink,
		LivePostLink:          updatedInfluencer.LivePostLink,
		LikesCount:            updatedInfluencer.LikesCount,
		CommentsCount:         updatedInfluencer.CommentsCount,
		ProductSentDate:       updatedInfluencer.ProductSentDate,
		ContentSubmittedDate:  updatedInfluencer.ContentSubmittedDate,
		ContentApprovedDate:   updatedInfluencer.ContentApprovedDate,
		ContentLiveDate:       updatedInfluencer.ContentLiveDate,
		PaymentDate:           updatedInfluencer.PaymentDate,
		CreatedAt:             updatedInfluencer.CreatedAt,
		UpdatedAt:             updatedInfluencer.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Influencer updated successfully",
		"data":    response,
	})
}
