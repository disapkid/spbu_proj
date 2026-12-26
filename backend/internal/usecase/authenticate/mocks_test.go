package authenticate

import (
	"context"
	"time"

	"spbu_proj/internal/domain/user"
)

type testRepository func(context.Context, string, time.Time) (user.SessionUser, error)

func (lookup testRepository) SessionUser(ctx context.Context, tokenHash string, now time.Time) (user.SessionUser, error) {
	return lookup(ctx, tokenHash, now)
}
