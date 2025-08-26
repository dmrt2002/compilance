package actions

import (
	"context"
	"net/http"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/influencer"
	"github.com/ZethicTech/micro-influencer-manager/internal/influencer/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ListInfluencers struct {
	entClient *ent.Client
}

func NewListInfluencers(entClient *ent.Client) *ListInfluencers {
	return &ListInfluencers{entClient: entClient}
}

func (a *ListInfluencers) Handle(c *gin.Context) {
	var query dto.ListInfluencersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid query params"})
		return
	}

	q := a.entClient.Influencer.Query()

	if query.CampaignID != uuid.Nil {
		q = q.Where(influencer.CampaignIDEQ(query.CampaignID))
	}
	if query.Status != "" {
		q = q.Where(influencer.StatusEQ(influencer.Status(query.Status)))
	}
	if query.PaymentStatus != "" {
		q = q.Where(influencer.PaymentStatusEQ(influencer.PaymentStatus(query.PaymentStatus)))
	}
	if query.InstagramHandle != "" {
		q = q.Where(influencer.InstagramHandleContainsFold(query.InstagramHandle))
	}
	if query.City != "" {
		q = q.Where(influencer.CityContainsFold(query.City))
	}
	if query.State != "" {
		q = q.Where(influencer.StateContainsFold(query.State))
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 || query.Limit > 100 {
		query.Limit = 20
	}

	total, err := q.Count(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to count influencers"})
		return
	}

	items, err := q.Offset((query.Page - 1) * query.Limit).Limit(query.Limit).All(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch influencers"})
		return
	}

	responses := make([]dto.InfluencerResponse, 0, len(items))
	for _, inf := range items {
		responses = append(responses, dto.InfluencerResponse{
			ID:                    inf.ID,
			CampaignID:            inf.CampaignID,
			Name:                  inf.Name,
			Email:                 inf.Email,
			Phone:                 inf.Phone,
			InstagramHandle:       inf.InstagramHandle,
			Address:               inf.Address,
			City:                  inf.City,
			State:                 inf.State,
			Pincode:               inf.Pincode,
			Status:                string(inf.Status),
			PaymentAmount:         inf.PaymentAmount,
			PaymentStatus:         string(inf.PaymentStatus),
			UPIID:                 inf.UpiID,
			ProductTrackingNumber: inf.ProductTrackingNumber,
			ContentDraftLink:      inf.ContentDraftLink,
			LivePostLink:          inf.LivePostLink,
			LikesCount:            inf.LikesCount,
			CommentsCount:         inf.CommentsCount,
			ProductSentDate:       inf.ProductSentDate,
			ContentSubmittedDate:  inf.ContentSubmittedDate,
			ContentApprovedDate:   inf.ContentApprovedDate,
			ContentLiveDate:       inf.ContentLiveDate,
			PaymentDate:           inf.PaymentDate,
			CreatedAt:             inf.CreatedAt,
			UpdatedAt:             inf.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Influencers fetched",
		"data": dto.InfluencerListResponse{
			Influencers: responses,
			Total:       total,
			Page:        query.Page,
			Limit:       query.Limit,
		},
	})
}
