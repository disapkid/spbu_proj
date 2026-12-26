package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

const accessibleDocumentQuery = `
	SELECT d.object_key, d.original_name
	FROM application_documents d
	JOIN applications a ON a.id = d.application_id
	WHERE a.id = ? AND d.id = ?
	  AND (a.user_id = ? OR EXISTS (SELECT 1 FROM user_data WHERE user_id = ? AND role = ?))`

func (s *SQLite) AccessibleDocument(ctx context.Context, userID string, applicationID, documentID int64) (application.Document, error) {
	var doc application.Document
	err := s.db.QueryRowContext(ctx, accessibleDocumentQuery,
		applicationID, documentID, userID, userID, user.RoleAdmin).Scan(&doc.Key, &doc.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return doc, domainerrors.ErrDocumentNotFound
	}
	return doc, err
}
