package get_application_list

import (
	"context"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

type Repository interface {
	List(ctx context.Context, userID string, status application.Status) ([]application.Application, error)
	ListAll(ctx context.Context, status application.Status) ([]application.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetApplicationList(ctx context.Context, actor user.SessionUser, requestedID string, status application.Status) ([]application.Application, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if actor.ID == "" {
		return nil, domainerrors.ErrUnauthorized
	}
	if requestedID != "" && requestedID != actor.ID {
		return nil, domainerrors.ErrForbidden
	}
	if actor.Role == user.RoleAdmin {
		return u.repo.ListAll(ctx, status)
	}
	return u.repo.List(ctx, actor.ID, status)
}
