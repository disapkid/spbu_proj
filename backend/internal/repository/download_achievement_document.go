package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

const achievementDocumentQuery = `
	SELECT d.object_key, d.original_name, d.size_bytes
	FROM achievement_documents d
	JOIN achievements h ON h.id = d.achievement_id
	JOIN applications a ON a.id = h.application_id
	WHERE d.id = ? AND (
		a.user_id = ? OR
		(a.status <> 'draft' AND EXISTS (SELECT 1 FROM user_data WHERE user_id = ? AND role = ?))
	)`

func (s *SQLite) AchievementDocument(ctx context.Context, userID string, documentID int64) (application.Document, error) {
	var doc application.Document
	err := s.db.QueryRowContext(ctx, achievementDocumentQuery,
		documentID, userID, userID, user.RoleAdmin).Scan(&doc.Key, &doc.Name, &doc.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return doc, domainerrors.ErrDocumentNotFound
	}
	return doc, err
}
