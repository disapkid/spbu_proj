package repository

import (
	"context"

	"spbu_proj/internal/domain/application"
)

const (
	applicationListOrder              = " ORDER BY a.submitted_at DESC, a.id DESC"
	listUserApplicationsQuery         = selectUserApplications + applicationListOrder
	listUserApplicationsByStatusQuery = selectUserApplications + " AND a.status = ?" + applicationListOrder
	listAllApplicationsQuery          = selectApplicationsBase + applicationListOrder
	listAllApplicationsByStatusQuery  = selectApplicationsBase + " AND a.status = ?" + applicationListOrder
)

func (s *SQLite) List(ctx context.Context, userID string, status application.Status) ([]application.Application, error) {
	if status == "" {
		return readApplications(ctx, s.db, listUserApplicationsQuery, userID)
	}
	return readApplications(ctx, s.db, listUserApplicationsByStatusQuery, userID, status)
}

func (s *SQLite) ListAll(ctx context.Context, status application.Status) ([]application.Application, error) {
	if status == "" {
		return readApplications(ctx, s.db, listAllApplicationsQuery)
	}
	return readApplications(ctx, s.db, listAllApplicationsByStatusQuery, status)
}
