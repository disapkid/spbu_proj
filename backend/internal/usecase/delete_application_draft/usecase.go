package delete_application_draft

import (
	"context"

	"spbu_proj/internal/usecase/internal/drafts"
)

type Repository interface {
	DiscardDraft(ctx context.Context, userID, revision string) ([]string, error)
}

type ObjectStore interface {
	Delete(ctx context.Context, key string) error
}

type UseCase struct {
	repo    Repository
	objects ObjectStore
}

func New(repo Repository, objects ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) Delete(ctx context.Context, userID, revision string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	keys, err := u.repo.DiscardDraft(ctx, userID, revision)
	if err != nil {
		return err
	}
	drafts.DeleteObjects(ctx, u.objects, keys)
	return nil
}
