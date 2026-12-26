package put_application

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

type PutApplicationHandler struct {
	update func(context.Context, user.SessionUser, int64, application.Draft, [][]file.Upload) (application.Application, error)
}

func New(update func(context.Context, user.SessionUser, int64, application.Draft, [][]file.Upload) (application.Application, error)) PutApplicationHandler {
	return PutApplicationHandler{update: update}
}

func (h PutApplicationHandler) PutApplication(ctx context.Context, req *gen.DraftFormMultipart, params gen.PutApplicationParams) (gen.PutApplicationRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	content, uploads, err := request.ApplicationForm(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	app, err := h.update(ctx, request.AuthenticatedUser(ctx), int64(params.ApplicationNumber), content, uploads)
	if err != nil {
		return nil, err
	}
	return response.OwnApplication(app), nil
}
