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

type GetCurrentUserAction struct {
	entClient *ent.Client
}

func NewGetCurrentUserAction(entClient *ent.Client) *GetCurrentUserAction {
	return &GetCurrentUserAction{
		entClient: entClient,
	}
}

type GetCurrentUserOutput struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

func (a *GetCurrentUserAction) Run(ctx context.Context, userID string) (*GetCurrentUserOutput, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	u, err := a.entClient.User.
		Query().
		Where(user.IDEQ(userUUID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &GetCurrentUserOutput{
		ID:     u.ID.String(),
		Name:   u.Name,
		Email:  u.Email,
		Role:   string(u.Role),
		Status: string(u.Status),
	}, nil
}

func (a *GetCurrentUserAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("UserID")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated")
			return
		}

		output, err := a.Run(c.Request.Context(), userID.(string))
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
