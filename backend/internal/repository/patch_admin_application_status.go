package repository

import (
	"context"
	"database/sql"
	"errors"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

const (
	applicationStatusQuery = `SELECT status FROM applications WHERE id = ?`

	updateApplicationStatusQuery = `
	UPDATE applications
	SET status = ?, reviewer_id = ?
	WHERE id = ? AND status = ?`
)

func (s *SQLite) UpdateStatus(ctx context.Context, reviewerID string, id int64, status model.Status) (model.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Application{}, err
	}
	defer tx.Rollback()

	var current model.Status
	err = tx.QueryRowContext(ctx, applicationStatusQuery, id).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Application{}, domainerrors.ErrApplicationNotFound
	}
	if err != nil {
		return model.Application{}, err
	}
	if !current.CanTransitionTo(status) {
		return model.Application{}, domainerrors.ErrInvalidStatusTransition
	}

	result, err := tx.ExecContext(ctx, updateApplicationStatusQuery, status, reviewerID, id, current)
	if err != nil {
		return model.Application{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return model.Application{}, err
	}
	if updated == 0 {
		return model.Application{}, domainerrors.ErrInvalidStatusTransition
	}
	return readByIDAndCommit(ctx, tx, id)
}
