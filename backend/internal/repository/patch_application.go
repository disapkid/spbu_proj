package repository

import (
	"context"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	patchapplication "spbu_proj/internal/usecase/patch_application"
)

const updateApplicationFieldsQuery = `
	UPDATE applications SET title = coalesce(?, title),
		description = coalesce(?, description)
	WHERE id = ? AND user_id = ?`

func (s *SQLite) Patch(ctx context.Context, userID string, id int64, changes patchapplication.Changes) (application.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Application{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, updateApplicationFieldsQuery, changes.Title, changes.Summary, id, userID)
	if err != nil {
		return application.Application{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return application.Application{}, err
	}
	if updated == 0 {
		return application.Application{}, domainerrors.ErrApplicationNotFound
	}
	return readAndCommit(ctx, tx, userID, id)
}
