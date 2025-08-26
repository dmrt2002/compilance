package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateInfluencerRequest struct {
	CampaignID      uuid.UUID `json:"campaign_id" binding:"required"`
	Name            string    `json:"name" binding:"required"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	InstagramHandle string    `json:"instagram_handle"`
	Address         string    `json:"address"`
	City            string    `json:"city"`
	State           string    `json:"state"`
	Pincode         string    `json:"pincode"`
	PaymentAmount   float64   `json:"payment_amount"`
	UPIID           string    `json:"upi_id"`
}

type UpdateInfluencerRequest struct {
	Name                  string  `json:"name"`
	Email                 string  `json:"email"`
	Phone                 string  `json:"phone"`
	InstagramHandle       string  `json:"instagram_handle"`
	Address               string  `json:"address"`
	City                  string  `json:"city"`
	State                 string  `json:"state"`
	Pincode               string  `json:"pincode"`
	Status                string  `json:"status"`
	PaymentAmount         float64 `json:"payment_amount"`
	PaymentStatus         string  `json:"payment_status"`
	UPIID                 string  `json:"upi_id"`
	ProductTrackingNumber string  `json:"product_tracking_number"`
	ContentDraftLink      string  `json:"content_draft_link"`
	LivePostLink          string  `json:"live_post_link"`
	LikesCount            int     `json:"likes_count"`
	CommentsCount         int     `json:"comments_count"`
}

type InfluencerResponse struct {
	ID                    uuid.UUID `json:"id"`
	CampaignID            uuid.UUID `json:"campaign_id"`
	Name                  string    `json:"name"`
	Email                 string    `json:"email"`
	Phone                 string    `json:"phone"`
	InstagramHandle       string    `json:"instagram_handle"`
	Address               string    `json:"address"`
	City                  string    `json:"city"`
	State                 string    `json:"state"`
	Pincode               string    `json:"pincode"`
	Status                string    `json:"status"`
	PaymentAmount         float64   `json:"payment_amount"`
	PaymentStatus         string    `json:"payment_status"`
	UPIID                 string    `json:"upi_id"`
	ProductTrackingNumber string    `json:"product_tracking_number"`
	ContentDraftLink      string    `json:"content_draft_link"`
	LivePostLink          string    `json:"live_post_link"`
	LikesCount            int       `json:"likes_count"`
	CommentsCount         int       `json:"comments_count"`
	ProductSentDate       time.Time `json:"product_sent_date"`
	ContentSubmittedDate  time.Time `json:"content_submitted_date"`
	ContentApprovedDate   time.Time `json:"content_approved_date"`
	ContentLiveDate       time.Time `json:"content_live_date"`
	PaymentDate           time.Time `json:"payment_date"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type InfluencerListResponse struct {
	Influencers []InfluencerResponse `json:"influencers"`
	Total       int                  `json:"total"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
}

type BulkImportInfluencersRequest struct {
	CampaignID  uuid.UUID                 `json:"campaign_id" binding:"required"`
	Influencers []CreateInfluencerRequest `json:"influencers" binding:"required"`
}

type ListInfluencersQuery struct {
	CampaignID      uuid.UUID `form:"campaign_id"`
	Status          string    `form:"status"`
	PaymentStatus   string    `form:"payment_status"`
	InstagramHandle string    `form:"instagram_handle"`
	City            string    `form:"city"`
	State           string    `form:"state"`
	Page            int       `form:"page,default=1"`
	Limit           int       `form:"limit,default=20"`
}

type BulkInviteInfluencersRequest struct {
	CampaignID    uuid.UUID   `json:"campaign_id" binding:"required"`
	InfluencerIDs []uuid.UUID `json:"influencer_ids" binding:"required"`
}
