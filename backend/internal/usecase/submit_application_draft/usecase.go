package submit_application_draft

import (
	"context"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/usecase/internal/drafts"
)

type Repository interface {
	drafts.Reader
	SubmitDraft(ctx context.Context, userID, revision string) (application.Application, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Submit(ctx context.Context, userID, revision string) (application.Application, error) {
	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	if revision == "" {
		return application.Application{}, domainerrors.ErrDraftConflict
	}
	draft, err := drafts.LoadForWrite(ctx, u.repo, userID, revision)
	if err != nil {
		return application.Application{}, err
	}
	if _, err := application.NormalizeTitle(draft.Title, true); err != nil {
		return application.Application{}, err
	}
	app := application.Application{Achievements: draft.Achievements}
	if err := app.ValidateAchievements(); err != nil {
		return application.Application{}, err
	}

	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	return u.repo.SubmitDraft(ctx, userID, revision)
}
