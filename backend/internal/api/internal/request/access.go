package request

import (
	"context"

	"spbu_proj/internal/domain/user"
)

type sessionUserKey struct{}

func WithAuthenticatedUser(ctx context.Context, session user.SessionUser) context.Context {
	return context.WithValue(ctx, sessionUserKey{}, session)
}

func AuthenticatedUser(ctx context.Context) user.SessionUser {
	session, _ := ctx.Value(sessionUserKey{}).(user.SessionUser)
	return session
}

func UserAccess(ctx context.Context, requestedID string) user.Access {
	return user.Access{AuthenticatedID: AuthenticatedUser(ctx).ID, RequestedID: requestedID}
}
