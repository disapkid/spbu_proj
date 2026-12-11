package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/model"
)

const avatarByUserIDQuery = `SELECT object_key, original_name, content_type, size_bytes FROM avatars WHERE user_id = ?`

func (s *SQLite) Avatar(ctx context.Context, userID string) (*model.Avatar, error) {
	var avatar model.Avatar
	err := s.db.QueryRowContext(ctx, avatarByUserIDQuery, userID).
		Scan(&avatar.Key, &avatar.Name, &avatar.ContentType, &avatar.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &avatar, nil
}
