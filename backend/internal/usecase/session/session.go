package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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
	SessionUserID(ctx context.Context, tokenHash string, now time.Time) (string, error)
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
	if err := u.repo.SaveSession(ctx, userID, hash, tokenHash(token), expiresAt); err != nil {
		return model.Session{}, err
	}
	return model.Session{UserID: userID, Token: token, ExpiresAt: expiresAt}, nil
}

func (u *UseCase) Authenticate(ctx context.Context, token string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return u.repo.SessionUserID(ctx, tokenHash(token), time.Now())
}

func tokenHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
