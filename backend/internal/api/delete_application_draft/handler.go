package delete_application_draft

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	gen "spbu_proj/internal/generated"
)

type DeleteApplicationDraftHandler struct {
	discard func(context.Context, string, string) error
}

func New(discard func(context.Context, string, string) error) DeleteApplicationDraftHandler {
	return DeleteApplicationDraftHandler{discard: discard}
}

func (h DeleteApplicationDraftHandler) DeleteApplicationDraft(ctx context.Context, params gen.DeleteApplicationDraftParams) (gen.DeleteApplicationDraftRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := h.discard(ctx, request.AuthenticatedUser(ctx).ID, params.Revision); err != nil {
		return nil, err
	}
	return &gen.DeleteApplicationDraftNoContent{}, nil
}
