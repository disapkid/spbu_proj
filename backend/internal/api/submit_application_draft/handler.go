package submit_application_draft

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

type SubmitApplicationDraftHandler struct {
	submit func(context.Context, string, string) (application.Application, error)
}

func New(submit func(context.Context, string, string) (application.Application, error)) SubmitApplicationDraftHandler {
	return SubmitApplicationDraftHandler{submit: submit}
}

func (h SubmitApplicationDraftHandler) SubmitApplicationDraft(ctx context.Context, req *gen.DraftSubmission) (gen.SubmitApplicationDraftRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	app, err := h.submit(ctx, request.AuthenticatedUser(ctx).ID, req.Revision)
	if err != nil {
		return nil, err
	}
	return response.OwnApplication(app), nil
}
