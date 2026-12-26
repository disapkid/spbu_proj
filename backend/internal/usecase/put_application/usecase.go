package put_application

import (
	"context"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
	"spbu_proj/internal/usecase/internal/drafts"
)

type Repository interface {
	OwnApplication(ctx context.Context, userID string, id int64) (application.Application, error)
	UpdateApplication(ctx context.Context, userID string, id int64, content application.Draft) (application.Application, []string, error)
}

type UseCase struct {
	repo    Repository
	objects drafts.ObjectStore
}

func New(repo Repository, objects drafts.ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) Update(ctx context.Context, actor user.SessionUser, id int64, content application.Draft, uploads [][]file.Upload) (application.Application, error) {
	if err := ctx.Err(); err != nil {
		return application.Application{}, err
	}
	if actor.ID == "" || actor.Role == user.RoleAdmin {
		return application.Application{}, domainerrors.ErrForbidden
	}
	if content.Revision == "" || len(uploads) != len(content.Achievements) {
		return application.Application{}, domainerrors.ErrInvalidRequest
	}
	current, err := u.repo.OwnApplication(ctx, actor.ID, id)
	if err != nil {
		return application.Application{}, err
	}
	if current.Status == application.Approved || current.Revision != content.Revision {
		return application.Application{}, domainerrors.ErrApplicationConflict
	}
	content.Title, err = application.NormalizeTitle(content.Title, true)
	if err != nil {
		return application.Application{}, err
	}
	if len(current.Achievements) != len(content.Achievements) {
		return application.Application{}, domainerrors.ErrChangedCategories
	}
	for i, item := range content.Achievements {
		if item.CategoryCode != current.Achievements[i].CategoryCode {
			return application.Application{}, domainerrors.ErrChangedCategories
		}
	}
	if err := drafts.PrepareAchievements(&content, current.Achievements, uploads); err != nil {
		return application.Application{}, err
	}
	app := application.Application{Achievements: content.Achievements}
	if err := app.ValidateAchievements(); err != nil {
		return application.Application{}, err
	}
	return drafts.SaveWithDocuments(ctx, u.objects, content, uploads, func() (application.Application, []string, error) {
		return u.repo.UpdateApplication(ctx, actor.ID, id, content)
	})
}
