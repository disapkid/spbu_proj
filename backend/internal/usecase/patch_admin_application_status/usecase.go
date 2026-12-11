package patch_admin_application_status

import (
	"context"
	"errors"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (model.Profile, error)
	UpdateStatus(ctx context.Context, reviewerID string, id int64, status model.Status) (model.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) PatchAdminApplicationStatus(ctx context.Context, authenticatedID string, id int64, status model.Status) (model.Application, error) {
	if err := ctx.Err(); err != nil {
		return model.Application{}, err
	}
	if authenticatedID == "" {
		return model.Application{}, domainerrors.ErrAdminForbidden
	}
	if !status.Valid() {
		return model.Application{}, domainerrors.ErrInvalidStatus
	}
	profile, err := u.repo.Profile(ctx, authenticatedID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrProfileNotFound) {
			return model.Application{}, domainerrors.ErrAdminForbidden
		}
		return model.Application{}, err
	}
	if !profile.IsAdmin() {
		return model.Application{}, domainerrors.ErrAdminForbidden
	}
	if err := ctx.Err(); err != nil {
		return model.Application{}, err
	}
	return u.repo.UpdateStatus(ctx, authenticatedID, id, status)
}
