package get_application_draft

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

type GetApplicationDraftHandler struct {
	get func(context.Context, string) (application.Draft, error)
}

func New(get func(context.Context, string) (application.Draft, error)) GetApplicationDraftHandler {
	return GetApplicationDraftHandler{get: get}
}

func (h GetApplicationDraftHandler) GetApplicationDraft(ctx context.Context) (gen.GetApplicationDraftRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	draft, err := h.get(ctx, request.AuthenticatedUser(ctx).ID)
	if err != nil {
		return nil, err
	}
	if draft.Revision == "" {
		return &gen.GetApplicationDraftNoContent{}, nil
	}
	return response.Draft(draft), nil
}
