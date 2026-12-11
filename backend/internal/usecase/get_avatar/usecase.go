package get_avatar

import (
	"context"
	"io"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Avatar(context.Context, string) (*model.Avatar, error)
}

type ObjectStore interface {
	Open(context.Context, string) (io.ReadCloser, error)
}

type UseCase struct {
	repo    Repository
	objects ObjectStore
}

func New(repo Repository, objects ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) GetAvatar(ctx context.Context, access model.UserAccess) (io.ReadCloser, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if err := access.Validate(); err != nil {
		return nil, "", err
	}
	avatar, err := u.repo.Avatar(ctx, access.AuthenticatedID)
	if err != nil || avatar == nil {
		return nil, "", err
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	body, err := u.objects.Open(ctx, avatar.Key)
	return body, avatar.ContentType, err
}
