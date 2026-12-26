package put_application_draft

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/file"
	gen "spbu_proj/internal/generated"
)

type PutApplicationDraftHandler struct {
	save func(context.Context, string, application.Draft, [][]file.Upload) (application.Draft, error)
}

func New(save func(context.Context, string, application.Draft, [][]file.Upload) (application.Draft, error)) PutApplicationDraftHandler {
	return PutApplicationDraftHandler{save: save}
}

func (h PutApplicationDraftHandler) PutApplicationDraft(ctx context.Context, req *gen.DraftFormMultipart) (gen.PutApplicationDraftRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	draft, uploads, err := request.ApplicationForm(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	saved, err := h.save(ctx, request.AuthenticatedUser(ctx).ID, draft, uploads)
	if err != nil {
		return nil, err
	}
	return response.Draft(saved), nil
}
