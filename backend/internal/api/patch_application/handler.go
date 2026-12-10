package patch_application

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type PatchApplicationHandler struct {
	patchApplication func(context.Context, model.UserAccess, int64, model.Changes) (model.Application, error)
}

func New(patchApplication func(context.Context, model.UserAccess, int64, model.Changes) (model.Application, error)) PatchApplicationHandler {
	return PatchApplicationHandler{patchApplication: patchApplication}
}

func (h PatchApplicationHandler) PatchApplication(ctx context.Context, req *gen.ApplicationPatch, params gen.PatchApplicationParams) (gen.PatchApplicationRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	id, changes := dto.ApplicationPatch(req, params.ApplicationNumber)
	if err := request.ValidateApplicationChanges(changes); err != nil {
		return nil, err
	}
	application, err := h.patchApplication(ctx, request.UserAccess(ctx, params.UserId), id, changes)
	if err != nil {
		return nil, err
	}
	return dto.Application(application), nil
}
