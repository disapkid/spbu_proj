package repository

import "context"

const loginExistsQuery = `SELECT EXISTS(SELECT 1 FROM users WHERE login = ?)`

func (s *SQLite) LoginExists(ctx context.Context, login string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, loginExistsQuery, login).Scan(&exists)
	return exists, err
}
