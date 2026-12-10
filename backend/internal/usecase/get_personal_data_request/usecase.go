package get_personal_data_request

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (model.Profile, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetPersonalData(ctx context.Context, access model.UserAccess) (model.Profile, error) {
	if err := ctx.Err(); err != nil {
		return model.Profile{}, err
	}
	if err := access.Validate(); err != nil {
		return model.Profile{}, err
	}
	return u.repo.Profile(ctx, access.AuthenticatedID)
}
