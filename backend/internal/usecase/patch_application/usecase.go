package patch_application

import (
	"context"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

type Repository interface {
	Patch(ctx context.Context, userID string, id int64, changes Changes) (application.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) PatchApplication(ctx context.Context, access user.Access, id int64, changes Changes) (application.Application, error) {
	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	if err := access.Validate(); err != nil {
		return application.Application{}, err
	}
	return u.repo.Patch(ctx, access.AuthenticatedID, id, changes)
}
