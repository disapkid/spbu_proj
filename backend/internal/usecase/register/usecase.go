package register

import (
	"context"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"

	"spbu_proj/internal/domain/model"
)

type Repository interface {
	CreateAccount(ctx context.Context, userID string, fields model.Registration, passwordHash string) error
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Register(ctx context.Context, fields model.Registration, password string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	hash, err := argon2id.CreateHash(password, &argon2id.Params{
		Memory: 64 * 1024, Iterations: 3, Parallelism: 1, SaltLength: 16, KeyLength: 32,
	})
	if err != nil {
		return "", err
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	userID := id.String()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := u.repo.CreateAccount(ctx, userID, fields, hash); err != nil {
		return "", err
	}
	return userID, nil
}
