package request

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type sessionUserKey struct{}

func WithAuthenticatedUser(ctx context.Context, user model.SessionUser) context.Context {
	return context.WithValue(ctx, sessionUserKey{}, user)
}

func AuthenticatedUser(ctx context.Context) model.SessionUser {
	user, _ := ctx.Value(sessionUserKey{}).(model.SessionUser)
	return user
}

func UserAccess(ctx context.Context, requestedID string) model.UserAccess {
	return model.UserAccess{AuthenticatedID: AuthenticatedUser(ctx).ID, RequestedID: requestedID}
}
