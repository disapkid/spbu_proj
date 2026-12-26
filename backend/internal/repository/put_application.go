package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

const (
	ownApplicationQuery    = selectUserApplications + " AND a.id = ?"
	updateApplicationQuery = `
		UPDATE applications SET title = ?, content_revision = ?
		WHERE id = ? AND user_id = ? AND content_revision = ?
		AND status IN ('submitted', 'on_work', 'rejected')
		AND EXISTS (SELECT 1 FROM user_data WHERE user_id = applications.user_id AND role <> 'admin')
		RETURNING id`
)

func (s *SQLite) OwnApplication(ctx context.Context, userID string, id int64) (application.Application, error) {
	apps, err := readApplications(ctx, s.db, ownApplicationQuery, userID, id)
	if err != nil {
		return application.Application{}, err
	}
	if len(apps) == 0 {
		return application.Application{}, domainerrors.ErrApplicationNotFound
	}
	return apps[0], nil
}

func (s *SQLite) UpdateApplication(ctx context.Context, userID string, id int64, content application.Draft) (application.Application, []string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Application{}, nil, err
	}
	defer tx.Rollback()

	// Approval or a competing edit can happen while the files are uploading.
	err = tx.QueryRowContext(ctx, updateApplicationQuery, content.Title, rand.Text(), id, userID, content.Revision).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return application.Application{}, nil, domainerrors.ErrApplicationConflict
	}
	if err != nil {
		return application.Application{}, nil, err
	}
	removed, err := replaceAchievements(ctx, tx, id, content.Achievements)
	if err != nil {
		return application.Application{}, nil, err
	}
	app, err := readByIDAndCommit(ctx, tx, id)
	if err != nil {
		return application.Application{}, nil, err
	}
	return app, removed, nil
}
