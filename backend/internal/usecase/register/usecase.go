package register

import (
	"context"
	"crypto/rand"

	"golang.org/x/crypto/bcrypt"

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
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	userID := rand.Text()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := u.repo.CreateAccount(ctx, userID, fields, string(hash)); err != nil {
		return "", err
	}
	return userID, nil
}
