package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateCampaignRequest struct {
	Name         string    `json:"name" binding:"required"`
	Description  string    `json:"description"`
	Brief        string    `json:"brief"`
	Deliverables []string  `json:"deliverables"`
	KeyMessages  []string  `json:"key_messages"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	Budget       float64   `json:"budget"`
	Currency     string    `json:"currency"`
}

type UpdateCampaignRequest struct {
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Brief        string    `json:"brief"`
	Deliverables []string  `json:"deliverables"`
	KeyMessages  []string  `json:"key_messages"`
	Status       string    `json:"status"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	Budget       float64   `json:"budget"`
	Currency     string    `json:"currency"`
}

type CampaignResponse struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Brief          string    `json:"brief"`
	Deliverables   []string  `json:"deliverables"`
	KeyMessages    []string  `json:"key_messages"`
	Status         string    `json:"status"`
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	Budget         float64   `json:"budget"`
	Currency       string    `json:"currency"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CampaignListResponse struct {
	Campaigns []CampaignResponse `json:"campaigns"`
	Total     int                `json:"total"`
	Page      int                `json:"page"`
	Limit     int                `json:"limit"`
}
