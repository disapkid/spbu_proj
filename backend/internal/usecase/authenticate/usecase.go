package authenticate

import (
	"context"
	"time"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	SessionUserID(ctx context.Context, tokenHash string, now time.Time) (string, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Authenticate(ctx context.Context, token string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return u.repo.SessionUserID(ctx, model.SessionTokenHash(token), time.Now())
}
