package get_personal_data

import (
	"context"

	"spbu_proj/internal/domain/user"
)

type repositoryFunc func(context.Context, string) (user.Profile, error)

func (f repositoryFunc) Profile(ctx context.Context, userID string) (user.Profile, error) {
	return f(ctx, userID)
}
