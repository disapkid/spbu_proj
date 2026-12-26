package put_application_draft

import (
	"context"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/usecase/internal/drafts"
)

type Repository interface {
	drafts.Reader
	SaveDraft(ctx context.Context, userID string, draft application.Draft) (application.Draft, []string, error)
}

type UseCase struct {
	repo    Repository
	objects drafts.ObjectStore
}

func New(repo Repository, objects drafts.ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) Save(ctx context.Context, userID string, draft application.Draft, uploads [][]file.Upload) (application.Draft, error) {
	if err := ctx.Err(); err != nil {
		return application.Draft{}, err
	}
	if len(uploads) != len(draft.Achievements) {
		return application.Draft{}, domainerrors.ErrInvalidRequest
	}
	if len(draft.Achievements) == 0 {
		return application.Draft{}, domainerrors.ErrNoAchievements
	}
	current, err := drafts.LoadForWrite(ctx, u.repo, userID, draft.Revision)
	if err != nil {
		return application.Draft{}, err
	}
	draft.Title, err = application.NormalizeTitle(draft.Title, false)
	if err != nil {
		return application.Draft{}, err
	}
	if err := drafts.PrepareAchievements(&draft, current.Achievements, uploads); err != nil {
		return application.Draft{}, err
	}
	return drafts.SaveWithDocuments(ctx, u.objects, draft, uploads, func() (application.Draft, []string, error) {
		return u.repo.SaveDraft(ctx, userID, draft)
	})
}
