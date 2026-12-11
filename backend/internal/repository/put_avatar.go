package repository

import (
	"context"
	"database/sql"
	"errors"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const (
	deletePreviousAvatarQuery = `DELETE FROM avatars WHERE user_id = ? RETURNING object_key`

	insertAvatarQuery = `
	INSERT INTO avatars (user_id, object_key, original_name, size_bytes, content_type)
	SELECT user_id, ?, ?, ?, ? FROM user_data WHERE user_id = ?`
)

func (s *SQLite) ReplaceAvatar(ctx context.Context, userID string, avatar model.Avatar) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var previousKey string
	err = tx.QueryRowContext(ctx, deletePreviousAvatarQuery, userID).Scan(&previousKey)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	result, err := tx.ExecContext(ctx, insertAvatarQuery,
		avatar.Key, avatar.Name, avatar.Size, avatar.ContentType, userID)
	if err != nil {
		return "", err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", domainerrors.ErrProfileNotFound
	}
	return previousKey, tx.Commit()
}
