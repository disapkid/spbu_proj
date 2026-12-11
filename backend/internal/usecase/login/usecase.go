package login

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const tokenTTL = 7 * 24 * time.Hour

type Repository interface {
	LoginCredentials(ctx context.Context, login string) (userID, passwordHash string, err error)
	SaveSession(ctx context.Context, userID, passwordHash, tokenHash string, expiresAt time.Time) error
}

type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Login(ctx context.Context, login, password string) (model.Session, error) {
	if err := ctx.Err(); err != nil {
		return model.Session{}, err
	}
	userID, hash, err := u.repo.LoginCredentials(ctx, login)
	if err != nil {
		return model.Session{}, err
	}
	if err := ctx.Err(); err != nil {
		return model.Session{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return model.Session{}, domainerrors.ErrInvalidCredentials
		}
		return model.Session{}, err
	}

	token := rand.Text()
	expiresAt := time.Now().UTC().Truncate(time.Second).Add(tokenTTL)
	if err := ctx.Err(); err != nil {
		return model.Session{}, err
	}
	if err := u.repo.SaveSession(ctx, userID, hash, model.SessionTokenHash(token), expiresAt); err != nil {
		return model.Session{}, err
	}
	return model.Session{UserID: userID, Token: token, ExpiresAt: expiresAt}, nil
}
