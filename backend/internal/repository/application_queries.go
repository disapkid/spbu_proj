package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

// Aggregate the two ordered collections separately so links and files never
// multiply each other's rows in the draft or application list.
const selectAchievements = `
	SELECT json_group_array(json_object(
		'CategoryCode', h.category_code, 'Description', h.description,
		'Links', json((SELECT json_group_array(link ORDER BY position)
		               FROM achievement_links WHERE achievement_id = h.id)),
		'Documents', json((SELECT json_group_array(json_object(
			'ID', id, 'Key', object_key, 'Name', original_name,
			'Size', size_bytes, 'ContentType', content_type
		) ORDER BY position) FROM achievement_documents WHERE achievement_id = h.id))
	) ORDER BY h.position)
	FROM achievements h WHERE h.application_id = a.id`

const (
	selectApplicationsBase = `
	SELECT a.id, a.content_revision, a.title, u.name, u.surname, u.department, a.status, date(a.submitted_at), (` + selectAchievements + `)
	FROM applications a
	JOIN user_data u ON u.user_id = a.user_id
	WHERE a.status <> 'draft'`

	selectUserApplications = selectApplicationsBase + " AND a.user_id = ?"
	applicationByIDQuery   = selectApplicationsBase + " AND a.id = ?"
)

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readApplications(ctx context.Context, db querier, query string, args ...any) ([]application.Application, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]application.Application, 0)
	for rows.Next() {
		var a application.Application
		var author user.Profile
		var date string
		var achievements []byte
		if err := rows.Scan(&a.ID, &a.Revision, &a.Title, &author.Name, &author.Surname, &a.Department, &a.Status, &date, &achievements); err != nil {
			return nil, err
		}
		a.AuthorName = author.FullName()
		if err := json.Unmarshal(achievements, &a.Achievements); err != nil {
			return nil, fmt.Errorf("read achievements: %w", err)
		}
		a.Date, err = time.Parse(time.DateOnly, date)
		if err != nil {
			return nil, fmt.Errorf("parse application date: %w", err)
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func readByIDAndCommit(ctx context.Context, tx *sql.Tx, id int64) (application.Application, error) {
	applications, err := readApplications(ctx, tx, applicationByIDQuery, id)
	if err != nil {
		return application.Application{}, err
	}
	if len(applications) == 0 {
		return application.Application{}, fmt.Errorf("application %d disappeared during write", id)
	}
	if err := tx.Commit(); err != nil {
		return application.Application{}, err
	}
	return applications[0], nil
}
