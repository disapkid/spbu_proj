package repository

import (
	"context"

	"spbu_proj/internal/domain/model"
)

const (
	applicationListOrder              = " ORDER BY a.created_at DESC, a.id DESC, d.id"
	listUserApplicationsQuery         = selectUserApplications + applicationListOrder
	listUserApplicationsByStatusQuery = selectUserApplications + " AND a.status = ?" + applicationListOrder
	listAllApplicationsQuery          = selectApplicationsBase + applicationListOrder
	listAllApplicationsByStatusQuery  = selectApplicationsBase + " WHERE a.status = ?" + applicationListOrder
)

func (s *SQLite) List(ctx context.Context, userID string, status model.Status) ([]model.Application, error) {
	if status == "" {
		return readApplications(ctx, s.db, listUserApplicationsQuery, userID)
	}
	return readApplications(ctx, s.db, listUserApplicationsByStatusQuery, userID, status)
}

func (s *SQLite) ListAll(ctx context.Context, status model.Status) ([]model.Application, error) {
	if status == "" {
		return readApplications(ctx, s.db, listAllApplicationsQuery)
	}
	return readApplications(ctx, s.db, listAllApplicationsByStatusQuery, status)
}
