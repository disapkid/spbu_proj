package check_login

import (
	"context"

	domainerrors "spbu_proj/internal/domain/errors"
)

type Repository interface {
	LoginExists(ctx context.Context, login string) (bool, error)
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) CheckLogin(ctx context.Context, login string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	exists, err := u.repo.LoginExists(ctx, login)
	if err != nil {
		return err
	}
	if exists {
		return domainerrors.ErrLoginTaken
	}
	return nil
}
