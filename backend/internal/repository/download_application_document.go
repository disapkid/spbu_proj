package repository

import (
	"context"
	"database/sql"
	"errors"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const accessibleDocumentQuery = `
	SELECT d.object_key, d.original_name
	FROM application_documents d
	JOIN applications a ON a.id = d.application_id
	WHERE a.id = ? AND d.id = ?
	  AND (a.user_id = ? OR EXISTS (SELECT 1 FROM user_data WHERE user_id = ? AND role = ?))`

func (s *SQLite) AccessibleDocument(ctx context.Context, userID string, applicationID, documentID int64) (model.Document, error) {
	var doc model.Document
	err := s.db.QueryRowContext(ctx, accessibleDocumentQuery,
		applicationID, documentID, userID, userID, model.RoleAdmin).Scan(&doc.Key, &doc.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return doc, domainerrors.ErrDocumentNotFound
	}
	return doc, err
}
