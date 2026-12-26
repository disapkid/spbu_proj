package patch_application

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/patch_application"
)

type PatchApplicationHandler struct {
	patchApplication func(context.Context, user.Access, int64, usecase.Changes) (application.Application, error)
}

func New(patchApplication func(context.Context, user.Access, int64, usecase.Changes) (application.Application, error)) PatchApplicationHandler {
	return PatchApplicationHandler{patchApplication: patchApplication}
}

func (h PatchApplicationHandler) PatchApplication(ctx context.Context, req *gen.ApplicationPatch, params gen.PatchApplicationParams) (gen.PatchApplicationRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	id, changes := applicationPatch(req, params.ApplicationNumber)
	if err := request.ValidateApplicationChanges(changes.Title, changes.Summary); err != nil {
		return nil, err
	}
	app, err := h.patchApplication(ctx, request.UserAccess(ctx, params.UserId), id, changes)
	if err != nil {
		return nil, err
	}
	return response.Application(app), nil
}
