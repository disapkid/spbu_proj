package patch_application

import (
	"context"

	"spbu_proj/internal/domain/application"
)

type repositoryFunc func(context.Context, string, int64, Changes) (application.Application, error)

func (f repositoryFunc) Patch(ctx context.Context, userID string, id int64, changes Changes) (application.Application, error) {
	return f(ctx, userID, id, changes)
}
