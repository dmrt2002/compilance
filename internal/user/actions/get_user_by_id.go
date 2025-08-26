package actions

import (
	"context"
	"fmt"
	"net/http"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/user"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetUserByIDAction struct {
	entClient *ent.Client
}

func NewGetUserByIDAction(entClient *ent.Client) *GetUserByIDAction {
	return &GetUserByIDAction{
		entClient: entClient,
	}
}

type GetUserByIDInput struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type GetUserByIDOutput struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

func (a *GetUserByIDAction) Run(ctx context.Context, input GetUserByIDInput) (*GetUserByIDOutput, error) {
	userID, err := uuid.Parse(input.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	u, err := a.entClient.User.
		Query().
		Where(user.IDEQ(userID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &GetUserByIDOutput{
		ID:     u.ID.String(),
		Name:   u.Name,
		Email:  u.Email,
		Role:   string(u.Role),
		Status: string(u.Status),
	}, nil
}

func (a *GetUserByIDAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input GetUserByIDInput
		if err := c.ShouldBindUri(&input); err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "Invalid user ID")
			return
		}

		output, err := a.Run(c.Request.Context(), input)
		if err != nil {
			if err.Error() == "user not found" {
				response.Error(c, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
				return
			}
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get user")
			return
		}

		response.JSON(c, http.StatusOK, output)
	}
}
