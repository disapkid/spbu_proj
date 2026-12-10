package request

import (
	"context"

	"spbu_proj/internal/domain/model"
)

type userIDContextKey struct{}

func WithAuthenticatedUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

func UserAccess(ctx context.Context, requestedID string) model.UserAccess {
	authenticatedID, _ := ctx.Value(userIDContextKey{}).(string)
	return model.UserAccess{AuthenticatedID: authenticatedID, RequestedID: requestedID}
}
