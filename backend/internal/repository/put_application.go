package repository

import (
	"context"

	"spbu_proj/internal/domain/model"
)

const (
	insertApplicationQuery = `
	INSERT INTO applications (user_id, title, description)
	VALUES (?, ?, ?) RETURNING id`

	insertApplicationDocumentQuery = `
	INSERT INTO application_documents (application_id, object_key, original_name, size_bytes, content_type)
	VALUES (?, ?, ?, ?, ?)`
)

func (s *SQLite) Create(ctx context.Context, userID string, fields model.Fields, documents []model.Document) (model.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Application{}, err
	}
	defer tx.Rollback()

	var id int64
	if err := tx.QueryRowContext(ctx, insertApplicationQuery, userID, fields.Title, fields.Summary).Scan(&id); err != nil {
		return model.Application{}, err
	}
	for _, doc := range documents {
		if _, err := tx.ExecContext(ctx, insertApplicationDocumentQuery, id, doc.Key, doc.Name, doc.Size, doc.ContentType); err != nil {
			return model.Application{}, err
		}
	}
	return readAndCommit(ctx, tx, userID, id)
}
