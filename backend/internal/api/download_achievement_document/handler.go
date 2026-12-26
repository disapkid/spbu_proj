package download_achievement_document

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	gen "spbu_proj/internal/generated"
)

type DownloadAchievementDocumentHandler struct {
	download func(context.Context, string, int64) ([]byte, string, error)
}

func New(download func(context.Context, string, int64) ([]byte, string, error)) DownloadAchievementDocumentHandler {
	return DownloadAchievementDocumentHandler{download: download}
}

func (h DownloadAchievementDocumentHandler) DownloadAchievementDocument(ctx context.Context, params gen.DownloadAchievementDocumentParams) (gen.DownloadAchievementDocumentRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, name, err := h.download(ctx, request.AuthenticatedUser(ctx).ID, int64(params.DocumentId))
	if err != nil {
		return nil, err
	}
	return documentResponse(body, name), nil
}
