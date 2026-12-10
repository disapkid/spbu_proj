package get_application_list_required

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	List(ctx context.Context, userID string, status model.Status) ([]model.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetApplicationList(ctx context.Context, access model.UserAccess, status model.Status) ([]model.Application, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := access.Validate(); err != nil {
		return nil, err
	}
	return u.repo.List(ctx, access.AuthenticatedID, status)
}
