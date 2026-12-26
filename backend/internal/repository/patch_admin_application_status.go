package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

const (
	applicationStatusQuery = `SELECT status FROM applications WHERE id = ?`

	updateApplicationStatusQuery = `
	UPDATE applications
	SET status = ?, reviewer_id = ?
	WHERE id = ? AND status = ?`
)

func (s *SQLite) UpdateStatus(ctx context.Context, reviewerID string, id int64, status application.Status) (application.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Application{}, err
	}
	defer tx.Rollback()

	var current application.Status
	err = tx.QueryRowContext(ctx, applicationStatusQuery, id).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return application.Application{}, domainerrors.ErrApplicationNotFound
	}
	if err != nil {
		return application.Application{}, err
	}
	if !current.CanTransitionTo(status) {
		return application.Application{}, domainerrors.ErrInvalidStatusTransition
	}

	result, err := tx.ExecContext(ctx, updateApplicationStatusQuery, status, reviewerID, id, current)
	if err != nil {
		return application.Application{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return application.Application{}, err
	}
	if updated == 0 {
		return application.Application{}, domainerrors.ErrInvalidStatusTransition
	}
	return readByIDAndCommit(ctx, tx, id)
}
