package get_application_list

import (
	"context"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type Repository interface {
	List(ctx context.Context, userID string, status model.Status) ([]model.Application, error)
	ListAll(ctx context.Context, status model.Status) ([]model.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetApplicationList(ctx context.Context, user model.SessionUser, requestedID string, status model.Status) ([]model.Application, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if user.ID == "" {
		return nil, domainerrors.ErrUnauthorized
	}
	if requestedID != "" && requestedID != user.ID {
		return nil, domainerrors.ErrForbidden
	}
	if user.Role == model.RoleAdmin {
		return u.repo.ListAll(ctx, status)
	}
	return u.repo.List(ctx, user.ID, status)
}
