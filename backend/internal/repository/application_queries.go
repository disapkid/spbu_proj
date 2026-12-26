package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"spbu_proj/internal/domain/application"
)

const selectApplicationsBase = `
	SELECT a.id, a.title, a.description, u.department, a.status, date(a.created_at),
	       d.id, d.original_name, d.size_bytes
	FROM applications a
	JOIN user_data u ON u.user_id = a.user_id
	LEFT JOIN application_documents d ON d.application_id = a.id`

const (
	selectUserApplications   = selectApplicationsBase + " WHERE a.user_id = ?"
	userApplicationByIDQuery = selectUserApplications + " AND a.id = ? ORDER BY d.id"
	applicationByIDQuery     = selectApplicationsBase + " WHERE a.id = ? ORDER BY d.id"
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
		var date string
		var name sql.NullString
		var documentID, size sql.NullInt64
		if err := rows.Scan(&a.ID, &a.Title, &a.Summary, &a.Department, &a.Status,
			&date, &documentID, &name, &size); err != nil {
			return nil, err
		}
		if len(result) == 0 || result[len(result)-1].ID != a.ID {
			a.Date, err = time.Parse(time.DateOnly, date)
			if err != nil {
				return nil, fmt.Errorf("parse application date: %w", err)
			}
			result = append(result, a)
		}
		if documentID.Valid {
			last := &result[len(result)-1]
			last.Documents = append(last.Documents, application.Document{ID: documentID.Int64, Name: name.String, Size: size.Int64})
		}
	}
	return result, rows.Err()
}

func readAndCommit(ctx context.Context, tx *sql.Tx, userID string, id int64) (application.Application, error) {
	applications, err := readApplications(ctx, tx, userApplicationByIDQuery, userID, id)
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
