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

type CreateUserAction struct {
	entClient *ent.Client
}

func NewCreateUserAction(entClient *ent.Client) *CreateUserAction {
	return &CreateUserAction{
		entClient: entClient,
	}
}

type CreateUserInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"omitempty,oneof=initiator reviewer approver admin"`
}

type CreateUserOutput struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

func (a *CreateUserAction) Run(ctx context.Context, input CreateUserInput) (*CreateUserOutput, error) {
	// Check if user already exists
	existingUser, err := a.entClient.User.
		Query().
		Where(user.EmailEQ(input.Email)).
		Only(ctx)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with this email already exists")
	}

	// Create user
	createBuilder := a.entClient.User.
		Create().
		SetName(input.Name).
		SetEmail(input.Email).
		SetPassword(input.Password)

	if input.Role != "" {
		createBuilder.SetRole(user.Role(input.Role))
	}

	u, err := createBuilder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &CreateUserOutput{
		ID:     u.ID.String(),
		Name:   u.Name,
		Email:  u.Email,
		Role:   string(u.Role),
		Status: string(u.Status),
	}, nil
}

func (a *CreateUserAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input CreateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "Invalid input data")
			return
		}

		output, err := a.Run(c.Request.Context(), input)
		if err != nil {
			if err.Error() == "user with this email already exists" {
				response.Error(c, http.StatusConflict, "USER_EXISTS", "User with this email already exists")
				return
			}
			response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create user")
			return
		}

		response.JSON(c, http.StatusCreated, output)
	}
}
