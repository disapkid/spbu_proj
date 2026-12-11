package request

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type userIDContextKey struct{}

func WithAuthenticatedUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

func AuthenticatedUser(ctx context.Context) string {
	authenticatedID, _ := ctx.Value(userIDContextKey{}).(string)
	return authenticatedID
}

func UserAccess(ctx context.Context, requestedID string) model.UserAccess {
	return model.UserAccess{AuthenticatedID: AuthenticatedUser(ctx), RequestedID: requestedID}
}
