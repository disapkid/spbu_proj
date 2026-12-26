package get_personal_data

import (
	"context"

	"spbu_proj/internal/domain/user"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (user.Profile, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetPersonalData(ctx context.Context, access user.Access) (user.Profile, error) {
	if err := ctx.Err(); err != nil {
		return user.Profile{}, err
	}
	if err := access.Validate(); err != nil {
		return user.Profile{}, err
	}
	return u.repo.Profile(ctx, access.AuthenticatedID)
}
