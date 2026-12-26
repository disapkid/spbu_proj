package get_application_list

import (
	"context"

	"spbu_proj/internal/domain/application"
)

type stubRepo struct {
	list    func(context.Context, string, application.Status) ([]application.Application, error)
	listAll func(context.Context, application.Status) ([]application.Application, error)
}

func (s stubRepo) List(ctx context.Context, userID string, status application.Status) ([]application.Application, error) {
	return s.list(ctx, userID, status)
}

func (s stubRepo) ListAll(ctx context.Context, status application.Status) ([]application.Application, error) {
	return s.listAll(ctx, status)
}
