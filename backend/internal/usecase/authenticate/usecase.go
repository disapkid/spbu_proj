package authenticate

import (
	"context"
	"time"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	SessionUser(ctx context.Context, tokenHash string, now time.Time) (model.SessionUser, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Authenticate(ctx context.Context, token string) (model.SessionUser, error) {
	if err := ctx.Err(); err != nil {
		return model.SessionUser{}, err
	}
	return u.repo.SessionUser(ctx, model.SessionTokenHash(token), time.Now())
}
