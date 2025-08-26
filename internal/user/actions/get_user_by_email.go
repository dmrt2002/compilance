package actions

import (
	"context"
	"fmt"
	"net/http"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/user"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
)

type GetUserByEmailAction struct {
	entClient *ent.Client
}

func NewGetUserByEmailAction(entClient *ent.Client) *GetUserByEmailAction {
	return &GetUserByEmailAction{
		entClient: entClient,
	}
}

type GetUserByEmailInput struct {
	Email string `json:"email" binding:"required,email"`
}

type GetUserByEmailOutput struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

func (a *GetUserByEmailAction) Run(ctx context.Context, input GetUserByEmailInput) (*GetUserByEmailOutput, error) {
	u, err := a.entClient.User.
		Query().
		Where(user.EmailEQ(input.Email)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &GetUserByEmailOutput{
		ID:     u.ID.String(),
		Name:   u.Name,
		Email:  u.Email,
		Role:   string(u.Role),
		Status: string(u.Status),
	}, nil
}

func (a *GetUserByEmailAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input GetUserByEmailInput
		if err := c.ShouldBindJSON(&input); err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "Invalid input data")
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
