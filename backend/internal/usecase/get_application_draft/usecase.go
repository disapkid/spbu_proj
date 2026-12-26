package get_application_draft

import (
	"context"

	"spbu_proj/internal/domain/application"
)

type Repository interface {
	LoadDraft(ctx context.Context, userID string) (application.Draft, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Get(ctx context.Context, userID string) (application.Draft, error) {
	if err := ctx.Err(); err != nil {
		return application.Draft{}, err
	}
	return u.repo.LoadDraft(ctx, userID)
}
