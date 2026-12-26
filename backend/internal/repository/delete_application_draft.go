package repository

import (
	"context"
	"database/sql"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

const deleteDraftQuery = `DELETE FROM applications WHERE user_id = ? AND status = 'draft' AND revision = ?`

func (s *SQLite) DiscardDraft(ctx context.Context, userID, revision string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	previous, err := takeDocuments(ctx, tx, takeDraftDocumentsQuery, userID)
	if err != nil {
		return nil, err
	}
	result, err := tx.ExecContext(ctx, deleteDraftQuery, userID, revision)
	if err != nil {
		return nil, err
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if deleted == 0 {
		return nil, domainerrors.ErrDraftConflict
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return documentKeys(previous), nil
}

const takeDraftDocumentsQuery = `
	DELETE FROM achievement_documents
	WHERE achievement_id IN (
		SELECT h.id FROM achievements h
		JOIN applications a ON a.id = h.application_id
		WHERE a.user_id = ? AND a.status = 'draft'
	)
	RETURNING id, object_key, original_name, size_bytes, content_type`

// A replacement reuses the retained IDs in this transaction. Only keys left
// after commit can be removed from object storage.
func takeDocuments(ctx context.Context, tx *sql.Tx, query string, arg any) (map[int64]application.Document, error) {
	rows, err := tx.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	previous := make(map[int64]application.Document)
	for rows.Next() {
		var doc application.Document
		if err := rows.Scan(&doc.ID, &doc.Key, &doc.Name, &doc.Size, &doc.ContentType); err != nil {
			return nil, err
		}
		previous[doc.ID] = doc
	}
	return previous, rows.Err()
}

func documentKeys(documents map[int64]application.Document) []string {
	keys := make([]string, 0, len(documents))
	for _, doc := range documents {
		keys = append(keys, doc.Key)
	}
	return keys
}
