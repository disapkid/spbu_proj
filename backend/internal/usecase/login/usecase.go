package login

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"golang.org/x/crypto/bcrypt"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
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

func (u *UseCase) Login(ctx context.Context, login, password string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	userID, hash, err := u.repo.LoginCredentials(ctx, login)
	if err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := verifyPassword(hash, password); err != nil {
		return Result{}, err
	}

	token := rand.Text()
	expiresAt := time.Now().UTC().Truncate(time.Second).Add(tokenTTL)
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if err := u.repo.SaveSession(ctx, userID, hash, user.SessionTokenHash(token), expiresAt); err != nil {
		return Result{}, err
	}
	return Result{UserID: userID, Token: token, ExpiresAt: expiresAt}, nil
}

func verifyPassword(hash, password string) error {
	if strings.HasPrefix(hash, "$argon2id$") {
		match, err := argon2id.ComparePasswordAndHash(password, hash)
		if err != nil {
			return err
		}
		if !match {
			return domainerrors.ErrInvalidCredentials
		}
		return nil
	}
	// Previously registered bcrypt passwords never exceeded 72 bytes.
	if len(password) > 72 {
		return domainerrors.ErrInvalidCredentials
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return domainerrors.ErrInvalidCredentials
	}
	return err
}
