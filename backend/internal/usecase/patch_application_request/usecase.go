package patch_application_request

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Patch(ctx context.Context, userID string, id int64, changes model.Changes) (model.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) PatchApplication(ctx context.Context, access model.UserAccess, id int64, changes model.Changes) (model.Application, error) {
	if err := ctx.Err(); err != nil {
		return model.Application{}, err
	}
	if err := access.Validate(); err != nil {
		return model.Application{}, err
	}
	return u.repo.Patch(ctx, access.AuthenticatedID, id, changes)
}
