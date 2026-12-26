package authenticate

import (
	"context"
	"time"

	"spbu_proj/internal/domain/user"
)

type Repository interface {
	SessionUser(ctx context.Context, tokenHash string, now time.Time) (user.SessionUser, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Authenticate(ctx context.Context, token string) (user.SessionUser, error) {
	if err := ctx.Err(); err != nil {
		return user.SessionUser{}, err
	}
	return u.repo.SessionUser(ctx, user.SessionTokenHash(token), time.Now())
}
