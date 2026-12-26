package patch_admin_application_status

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	gen "spbu_proj/internal/generated"
)

type PatchAdminApplicationStatusHandler struct {
	patchStatus func(context.Context, string, int64, application.Status, string) (application.Application, error)
}

func New(patchStatus func(context.Context, string, int64, application.Status, string) (application.Application, error)) PatchAdminApplicationStatusHandler {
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
	id, status := applicationStatusPatch(req, params.ApplicationNumber)
	if !status.Valid() {
		return nil, domainerrors.ErrInvalidStatus
	}
	app, err := h.patchStatus(ctx, request.AuthenticatedUser(ctx).ID, id, status, req.Revision.Or(""))
	if err != nil {
		return nil, err
	}
	return response.Application(app), nil
}
