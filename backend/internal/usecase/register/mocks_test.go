package register

import "context"

type repositoryFunc func(context.Context, string, Fields, string) error

func (f repositoryFunc) CreateAccount(ctx context.Context, userID string, fields Fields, hash string) error {
	return f(ctx, userID, fields, hash)
}
