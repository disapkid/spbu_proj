package repository

import (
	"context"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const updateApplicationFieldsQuery = `
	UPDATE applications SET title = coalesce(?, title),
		description = coalesce(?, description)
	WHERE id = ? AND user_id = ?`

func (s *SQLite) Patch(ctx context.Context, userID string, id int64, changes model.Changes) (model.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Application{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, updateApplicationFieldsQuery, changes.Title, changes.Summary, id, userID)
	if err != nil {
		return model.Application{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return model.Application{}, err
	}
	if updated == 0 {
		return model.Application{}, domainerrors.ErrApplicationNotFound
	}
	return readAndCommit(ctx, tx, userID, id)
}
