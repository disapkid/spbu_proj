package login

import (
	"context"
	"time"
)

type testRepository struct {
	credentials func(context.Context, string) (string, string, error)
	save        func(context.Context, string, string, string, time.Time) error
}

func (r testRepository) LoginCredentials(ctx context.Context, login string) (string, string, error) {
	return r.credentials(ctx, login)
}

func (r testRepository) SaveSession(ctx context.Context, userID, passwordHash, tokenHash string, expiresAt time.Time) error {
	return r.save(ctx, userID, passwordHash, tokenHash, expiresAt)
}
