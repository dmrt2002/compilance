package actions

import (
	"context"
	"net/http"

	authdto "github.com/ZethicTech/micro-influencer-manager/internal/auth/dto"
	"github.com/ZethicTech/micro-influencer-manager/internal/config"
	userActions "github.com/ZethicTech/micro-influencer-manager/internal/user/actions"
	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterAction struct {
	GetUserByEmailAction *userActions.GetUserByEmailAction
	CreateUserAction     *userActions.CreateUserAction
	Config               *config.Config
}

func NewRegisterAction(
	getUserByEmailAction *userActions.GetUserByEmailAction,
	createUserAction *userActions.CreateUserAction,
	cfg *config.Config,
) *RegisterAction {
	return &RegisterAction{
		GetUserByEmailAction: getUserByEmailAction,
		CreateUserAction:     createUserAction,
		Config:               cfg,
	}
}

func (a *RegisterAction) Run(ctx context.Context, input *authdto.RegisterRequest, c *gin.Context) {
	// Check if user already exists
	_, err := a.GetUserByEmailAction.Run(ctx, userActions.GetUserByEmailInput{Email: input.Email})
	if err == nil {
		response.Error(c, http.StatusConflict, "USER_EXISTS", "User with this email already exists")
		return
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "PASSWORD_HASH_ERROR", "Failed to process password")
		return
	}

	// Create user
	userData := userActions.CreateUserInput{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     input.Role,
	}

	user, err := a.CreateUserAction.Run(ctx, userData)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "USER_CREATION_ERROR", "Failed to create user")
		return
	}

	response.JSON(c, http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func (a *RegisterAction) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, exists := c.Get("validatedBody")
		if !exists {
			c.JSON(http.StatusBadRequest, gin.H{"error": "validated body not found"})
			return
		}

		input, ok := v.(authdto.RegisterRequest)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid validated body type"})
			return
		}

		a.Run(c.Request.Context(), &input, c)
	}
}
