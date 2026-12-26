package repository

import (
	"context"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

const submitDraftQuery = `
	UPDATE applications
	SET status = 'submitted', submitted_at = strftime('%Y-%m-%d %H:%M:%f', 'now'), content_revision = revision, revision = NULL
	WHERE user_id = ? AND status = 'draft' AND revision = ?
	RETURNING id`

func (s *SQLite) SubmitDraft(ctx context.Context, userID, revision string) (application.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Application{}, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx, submitDraftQuery, userID, revision).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return application.Application{}, domainerrors.ErrDraftConflict
	}
	if err != nil {
		return application.Application{}, err
	}
	return readByIDAndCommit(ctx, tx, id)
}
