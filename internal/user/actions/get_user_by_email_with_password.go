package actions

import (
	"context"
	"fmt"

	ent "github.com/ZethicTech/micro-influencer-manager/ent/generated"
	"github.com/ZethicTech/micro-influencer-manager/ent/generated/user"
)

type GetUserByEmailWithPasswordAction struct {
	entClient *ent.Client
}

func NewGetUserByEmailWithPasswordAction(entClient *ent.Client) *GetUserByEmailWithPasswordAction {
	return &GetUserByEmailWithPasswordAction{
		entClient: entClient,
	}
}

type GetUserByEmailWithPasswordInput struct {
	Email string
}

func (a *GetUserByEmailWithPasswordAction) Run(ctx context.Context, input GetUserByEmailWithPasswordInput) (*ent.User, error) {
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

	return u, nil
}
