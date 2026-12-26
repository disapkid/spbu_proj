package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

const (
	applicationStatusQuery = `SELECT status, content_revision FROM applications WHERE id = ? AND status <> 'draft'`

	updateApplicationStatusQuery = `
	UPDATE applications
	SET status = ?, reviewer_id = ?
	WHERE id = ? AND status = ? AND content_revision = ?`
)

func (s *SQLite) UpdateStatus(ctx context.Context, reviewerID string, id int64, status application.Status, revision string) (application.Application, error) {
	// A deferred SQLite transaction cannot always upgrade a read lock while
	// the author is writing. Read first, then recheck both values in UPDATE.
	var current application.Status
	var currentRevision string
	err := s.db.QueryRowContext(ctx, applicationStatusQuery, id).Scan(&current, &currentRevision)
	if errors.Is(err, sql.ErrNoRows) {
		return application.Application{}, domainerrors.ErrApplicationNotFound
	}
	if err != nil {
		return application.Application{}, err
	}
	if revision != "" && revision != currentRevision {
		return application.Application{}, domainerrors.ErrApplicationConflict
	}
	if !current.CanTransitionTo(status) {
		return application.Application{}, domainerrors.ErrInvalidStatusTransition
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Application{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, updateApplicationStatusQuery, status, reviewerID, id, current, currentRevision)
	if err != nil {
		return application.Application{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return application.Application{}, err
	}
	if updated == 0 {
		return application.Application{}, domainerrors.ErrApplicationConflict
	}
	return readByIDAndCommit(ctx, tx, id)
}
