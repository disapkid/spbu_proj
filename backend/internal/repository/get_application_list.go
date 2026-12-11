package repository

import (
	"context"

	"spbu_proj/internal/domain/model"
)

func (s *SQLite) List(ctx context.Context, userID string, status model.Status) ([]model.Application, error) {
	query := selectApplications
	args := []any{userID}
	if status != "" {
		query += " AND a.status = ?"
		args = append(args, status)
	}
	return readApplications(ctx, s.db, query+" ORDER BY a.created_at DESC, a.id DESC, d.id", args...)
}

func (s *SQLite) ListAll(ctx context.Context, status model.Status) ([]model.Application, error) {
	query := selectApplicationsBase
	var args []any
	if status != "" {
		query += " WHERE a.status = ?"
		args = append(args, status)
	}
	return readApplications(ctx, s.db, query+" ORDER BY a.created_at DESC, a.id DESC, d.id", args...)
}
