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
	createDraftQuery = `
		INSERT INTO applications (user_id, revision, title)
		VALUES (?, ?, ?) ON CONFLICT (user_id) WHERE status = 'draft' DO NOTHING
		RETURNING id`
	updateDraftQuery = `
		UPDATE applications SET revision = ?, title = ?
		WHERE user_id = ? AND status = 'draft' AND revision = ? RETURNING id`
	takeApplicationDocumentsQuery = `
		DELETE FROM achievement_documents
		WHERE achievement_id IN (SELECT id FROM achievements WHERE application_id = ?)
		RETURNING id, object_key, original_name, size_bytes, content_type`
	clearAchievementsQuery = `DELETE FROM achievements WHERE application_id = ?`
)

func (s *SQLite) SaveDraft(ctx context.Context, userID string, draft application.Draft) (application.Draft, []string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return application.Draft{}, nil, err
	}
	defer tx.Rollback()

	var id int64
	if draft.Revision == "" {
		err = tx.QueryRowContext(ctx, createDraftQuery, userID, rand.Text(), draft.Title).Scan(&id)
	} else {
		err = tx.QueryRowContext(ctx, updateDraftQuery, rand.Text(), draft.Title, userID, draft.Revision).Scan(&id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return application.Draft{}, nil, domainerrors.ErrDraftConflict
	}
	if err != nil {
		return application.Draft{}, nil, err
	}
	removed, err := replaceAchievements(ctx, tx, id, draft.Achievements)
	if err != nil {
		return application.Draft{}, nil, err
	}
	saved, err := readDraft(tx.QueryRowContext(ctx, selectDraftQuery, userID))
	if err != nil {
		return application.Draft{}, nil, err
	}
	if err := tx.Commit(); err != nil {
		return application.Draft{}, nil, err
	}
	return saved, removed, nil
}

func replaceAchievements(ctx context.Context, tx *sql.Tx, id int64, achievements []application.Achievement) ([]string, error) {
	previous, err := takeDocuments(ctx, tx, takeApplicationDocumentsQuery, id)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, clearAchievementsQuery, id); err != nil {
		return nil, err
	}
	for i, achievement := range achievements {
		if err := insertAchievement(ctx, tx, id, i, achievement, previous); err != nil {
			return nil, err
		}
	}
	return documentKeys(previous), nil
}

const (
	insertAchievementQuery = `
		INSERT INTO achievements (application_id, position, category_code, description)
		VALUES (?, ?, ?, ?) RETURNING id`
	insertLinkQuery     = `INSERT INTO achievement_links (achievement_id, position, link) VALUES (?, ?, ?)`
	insertEvidenceQuery = `
		INSERT INTO achievement_documents (id, achievement_id, position, object_key, original_name, size_bytes, content_type)
		VALUES (NULLIF(?, 0), ?, ?, ?, ?, ?, ?)`
)

func insertAchievement(ctx context.Context, tx *sql.Tx, applicationID int64, position int, a application.Achievement, previous map[int64]application.Document) error {
	var id int64
	if err := tx.QueryRowContext(ctx, insertAchievementQuery, applicationID, position, a.CategoryCode, a.Description).Scan(&id); err != nil {
		return err
	}
	for i, link := range a.Links {
		if _, err := tx.ExecContext(ctx, insertLinkQuery, id, i, link); err != nil {
			return err
		}
	}
	for i, doc := range a.Documents {
		if doc.ID != 0 {
			stored, ok := previous[doc.ID]
			if !ok {
				return domainerrors.ErrInvalidDraftDocument
			}
			delete(previous, doc.ID)
			doc = stored
		}
		if _, err := tx.ExecContext(ctx, insertEvidenceQuery, doc.ID, id, i, doc.Key, doc.Name, doc.Size, doc.ContentType); err != nil {
			return err
		}
	}
	return nil
}
