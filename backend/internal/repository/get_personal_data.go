package repository

import (
	"context"
	"database/sql"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

func (s *SQLite) Profile(ctx context.Context, userID string) (p model.Profile, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT user_id, name, surname, email, department, role, term FROM user_data WHERE user_id = ?`, userID).
		Scan(&p.ID, &p.Name, &p.Surname, &p.NotificationEmail, &p.Department, &p.Role, &p.Term)
	if err == sql.ErrNoRows {
		return p, domainerrors.ErrProfileNotFound
	}
	return p, err
}
