package drafts

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

type Reader interface {
	Profile(ctx context.Context, userID string) (user.Profile, error)
	LoadDraft(ctx context.Context, userID string) (application.Draft, error)
}

func LoadForWrite(ctx context.Context, repo Reader, userID, revision string) (application.Draft, error) {
	if err := ctx.Err(); err != nil {
		return application.Draft{}, err
	}
	profile, err := repo.Profile(ctx, userID)
	if errors.Is(err, domainerrors.ErrProfileNotFound) {
		return application.Draft{}, domainerrors.ErrMissingProfile
	}
	if err != nil {
		return application.Draft{}, err
	}
	if profile.IsAdmin() {
		return application.Draft{}, domainerrors.ErrAdminCannotSubmit
	}

	if err := ctx.Err(); err != nil {
		return application.Draft{}, err
	}
	current, err := repo.LoadDraft(ctx, userID)
	if err != nil {
		return application.Draft{}, err
	}
	if current.Revision != revision {
		return application.Draft{}, domainerrors.ErrDraftConflict
	}
	return current, nil
}

type ObjectCleaner interface {
	Delete(ctx context.Context, key string) error
}

func DeleteObjects(ctx context.Context, objects ObjectCleaner, keys []string) {
	if len(keys) == 0 {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	for _, key := range keys {
		if err := objects.Delete(cleanupCtx, key); err != nil {
			slog.ErrorContext(cleanupCtx, "delete unused achievement document", "key", key, "error", err)
		}
	}
}
