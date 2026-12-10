package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
)

func (s *SQLite) LoginCredentials(ctx context.Context, login string) (string, string, error) {
	var userID, hash string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, password_hash FROM users WHERE login = ? AND password_hash IS NOT NULL`, login).
		Scan(&userID, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", domainerrors.ErrInvalidCredentials
	}
	return userID, hash, err
}

func (s *SQLite) SaveSession(ctx context.Context, userID, passwordHash, tokenHash string, expiresAt time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE users SET auth_token_hash = ?, auth_token_expires_at = ?
		WHERE id = ? AND password_hash = ?`, tokenHash, expiresAt.Unix(), userID, passwordHash)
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

func (s *SQLite) SessionUserID(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	var userID string
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM users WHERE auth_token_hash = ? AND auth_token_expires_at > ?`, tokenHash, now.Unix()).
		Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domainerrors.ErrUnauthorized
	}
	return userID, err
}
