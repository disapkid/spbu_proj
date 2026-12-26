package patch_admin_application_status

import (
	"context"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

type stubRepo struct {
	profile func(context.Context, string) (user.Profile, error)
	update  func(context.Context, string, int64, application.Status, string) (application.Application, error)
}

func (s stubRepo) Profile(ctx context.Context, userID string) (user.Profile, error) {
	return s.profile(ctx, userID)
}

func (s stubRepo) UpdateStatus(ctx context.Context, reviewerID string, id int64, status application.Status, revision string) (application.Application, error) {
	return s.update(ctx, reviewerID, id, status, revision)
}
