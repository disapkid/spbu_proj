package repository

import "context"

func (s *SQLite) LoginExists(ctx context.Context, login string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE login = ?)`, login).Scan(&exists)
	return exists, err
}
