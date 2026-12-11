package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const (
	loginCredentialsQuery = `SELECT id, password_hash FROM users WHERE login = ? AND password_hash IS NOT NULL`

	saveSessionQuery = `
	UPDATE users SET auth_token_hash = ?, auth_token_expires_at = ?
	WHERE id = ? AND password_hash = ?`

	sessionUserQuery = `
	SELECT u.id, coalesce(p.role, '')
	FROM users u LEFT JOIN user_data p ON p.user_id = u.id
	WHERE u.auth_token_hash = ? AND u.auth_token_expires_at > ?`
)

func (s *SQLite) LoginCredentials(ctx context.Context, login string) (string, string, error) {
	var userID, hash string
	err := s.db.QueryRowContext(ctx, loginCredentialsQuery, login).
		Scan(&userID, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", domainerrors.ErrInvalidCredentials
	}
	return userID, hash, err
}

func (s *SQLite) SaveSession(ctx context.Context, userID, passwordHash, tokenHash string, expiresAt time.Time) error {
	result, err := s.db.ExecContext(ctx, saveSessionQuery, tokenHash, expiresAt.Unix(), userID, passwordHash)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domainerrors.ErrInvalidCredentials
	}
	return nil
}

func (s *SQLite) SessionUser(ctx context.Context, tokenHash string, now time.Time) (model.SessionUser, error) {
	var user model.SessionUser
	err := s.db.QueryRowContext(ctx, sessionUserQuery, tokenHash, now.Unix()).
		Scan(&user.ID, &user.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return model.SessionUser{}, domainerrors.ErrUnauthorized
	}
	return user, err
}
