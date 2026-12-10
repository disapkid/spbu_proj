package api

import (
	"context"
	"errors"
	"log/slog"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/generated"
	"spbu_proj/internal/usecase/session"
)

type bearerAuth struct {
	sessions *session.UseCase
}

func (a bearerAuth) HandleBearerAuth(ctx context.Context, _ generated.OperationName, auth generated.BearerAuth) (context.Context, error) {
	if err := ctx.Err(); err != nil {
		return ctx, err
	}
	if auth.Token == "" {
		return ctx, domainerrors.ErrUnauthorized
	}
	userID, err := a.sessions.Authenticate(ctx, auth.Token)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return ctx, err
		}
		if !errors.Is(err, domainerrors.ErrUnauthorized) {
			slog.ErrorContext(ctx, "session lookup failed", "error", err)
			return ctx, domainerrors.ErrInternal
		}
		return ctx, domainerrors.ErrUnauthorized
	}
	return request.WithAuthenticatedUser(ctx, userID), nil
}
