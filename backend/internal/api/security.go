package api

import (
	"context"
	"errors"
	"log/slog"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
	"spbu_proj/internal/generated"
)

type bearerAuth struct {
	authenticate func(context.Context, string) (user.SessionUser, error)
}

func (a bearerAuth) HandleBearerAuth(ctx context.Context, operation generated.OperationName, auth generated.BearerAuth) (context.Context, error) {
	if err := ctx.Err(); err != nil {
		return ctx, err
	}
	if auth.Token == "" {
		return ctx, domainerrors.ErrUnauthorized
	}
	session, err := a.authenticate(ctx, auth.Token)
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
	if session.Role == user.RoleAdmin {
		switch operation {
		case generated.PutApplicationOperation:
			return ctx, domainerrors.ErrForbidden
		case generated.GetApplicationDraftOperation,
			generated.PutApplicationDraftOperation, generated.DeleteApplicationDraftOperation,
			generated.SubmitApplicationDraftOperation:
			return ctx, domainerrors.ErrAdminCannotSubmit
		}
	}
	return request.WithAuthenticatedUser(ctx, session), nil
}
