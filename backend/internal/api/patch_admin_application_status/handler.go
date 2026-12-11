package patch_admin_application_status

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type PatchAdminApplicationStatusHandler struct {
	patchStatus func(context.Context, string, int64, model.Status) (model.Application, error)
}

func New(patchStatus func(context.Context, string, int64, model.Status) (model.Application, error)) PatchAdminApplicationStatusHandler {
	return PatchAdminApplicationStatusHandler{patchStatus: patchStatus}
}

func (h PatchAdminApplicationStatusHandler) PatchAdminApplicationStatus(
	ctx context.Context,
	req *gen.ApplicationStatusPatch,
	params gen.PatchAdminApplicationStatusParams,
) (gen.PatchAdminApplicationStatusRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	id, status := dto.ApplicationStatusPatch(req, params.ApplicationNumber)
	if !status.Valid() {
		return nil, domainerrors.ErrInvalidStatus
	}
	application, err := h.patchStatus(ctx, request.AuthenticatedUser(ctx).ID, id, status)
	if err != nil {
		return nil, err
	}
	return dto.Application(application), nil
}
