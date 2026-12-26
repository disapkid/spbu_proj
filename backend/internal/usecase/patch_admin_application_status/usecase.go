package patch_admin_application_status

import (
	"context"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (user.Profile, error)
	UpdateStatus(ctx context.Context, reviewerID string, id int64, status application.Status, revision string) (application.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) PatchAdminApplicationStatus(ctx context.Context, authenticatedID string, id int64, status application.Status, revision string) (application.Application, error) {
	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	if authenticatedID == "" {
		return application.Application{}, domainerrors.ErrAdminForbidden
	}
	if !status.Valid() {
		return application.Application{}, domainerrors.ErrInvalidStatus
	}
	profile, err := u.repo.Profile(ctx, authenticatedID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrProfileNotFound) {
			return application.Application{}, domainerrors.ErrAdminForbidden
		}
		return application.Application{}, err
	}
	if !profile.IsAdmin() {
		return application.Application{}, domainerrors.ErrAdminForbidden
	}
	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	return u.repo.UpdateStatus(ctx, authenticatedID, id, status, revision)
}
