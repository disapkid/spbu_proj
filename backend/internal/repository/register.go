package repository

import (
	"context"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/usecase/register"
)

const (
	insertUserQuery = `
	INSERT INTO users (id, login, password_hash) VALUES (?, ?, ?)
	ON CONFLICT(login) DO NOTHING`

	insertUserProfileQuery = `
	INSERT INTO user_data (user_id, name, surname, role, department, email, term)
	VALUES (?, ?, ?, '', '', ?, '')`
)

func (s *SQLite) CreateAccount(ctx context.Context, userID string, fields register.Fields, passwordHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, insertUserQuery, userID, fields.Login, passwordHash)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted == 0 {
		return domainerrors.ErrLoginTaken
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, insertUserProfileQuery, userID, fields.Name, fields.Surname, fields.NotificationEmail); err != nil {
		return err
	}
	return tx.Commit()
}
