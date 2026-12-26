package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"spbu_proj/internal/domain/application"
)

const selectDraftQuery = `
	SELECT revision, title, (` + selectAchievements + `)
	FROM applications a WHERE user_id = ? AND status = 'draft'`

func (s *SQLite) LoadDraft(ctx context.Context, userID string) (application.Draft, error) {
	draft, err := readDraft(s.db.QueryRowContext(ctx, selectDraftQuery, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return application.Draft{}, nil
	}
	return draft, err
}

func readDraft(row *sql.Row) (application.Draft, error) {
	var draft application.Draft
	var data []byte
	if err := row.Scan(&draft.Revision, &draft.Title, &data); err != nil {
		return application.Draft{}, err
	}
	if err := json.Unmarshal(data, &draft.Achievements); err != nil {
		return application.Draft{}, err
	}
	return draft, nil
}
