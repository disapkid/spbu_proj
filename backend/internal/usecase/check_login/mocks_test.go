package check_login

import "context"

type repositoryFunc func(context.Context, string) (bool, error)

func (f repositoryFunc) LoginExists(ctx context.Context, login string) (bool, error) {
	return f(ctx, login)
}
