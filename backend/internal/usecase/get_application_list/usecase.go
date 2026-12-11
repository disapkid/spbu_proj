package get_application_list

import (
	"context"
	"errors"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (model.Profile, error)
	List(ctx context.Context, userID string, status model.Status) ([]model.Application, error)
	ListAll(ctx context.Context, status model.Status) ([]model.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) GetApplicationList(ctx context.Context, access model.UserAccess, role model.Role, status model.Status) ([]model.Application, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch role {
	case model.RoleTeacher:
		if access.RequestedID == "" {
			return nil, domainerrors.ErrInvalidParams
		}
		if err := access.Validate(); err != nil {
			return nil, err
		}
		return u.repo.List(ctx, access.AuthenticatedID, status)
	case model.RoleAdmin:
		if access.AuthenticatedID == "" {
			return nil, domainerrors.ErrAdminForbidden
		}
		if access.RequestedID != "" {
			if err := access.Validate(); err != nil {
				return nil, err
			}
		}
		profile, err := u.repo.Profile(ctx, access.AuthenticatedID)
		if err != nil {
			if errors.Is(err, domainerrors.ErrProfileNotFound) {
				return nil, domainerrors.ErrAdminForbidden
			}
			return nil, err
		}
		if !profile.IsAdmin() {
			return nil, domainerrors.ErrAdminForbidden
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return u.repo.ListAll(ctx, status)
	default:
		return nil, domainerrors.ErrInvalidParams
	}
}
