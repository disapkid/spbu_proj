package download_application_document

import (
	"context"
	"io"
	"mime"
	"path"
	"strings"

	"spbu_proj/internal/api/internal/request"
	gen "spbu_proj/internal/generated"
)

type DownloadDocumentHandler struct {
	download func(context.Context, string, int64, int64) (io.ReadCloser, string, error)
}

func New(download func(context.Context, string, int64, int64) (io.ReadCloser, string, error)) DownloadDocumentHandler {
	return DownloadDocumentHandler{download: download}
}

func (h DownloadDocumentHandler) DownloadApplicationDocument(ctx context.Context, params gen.DownloadApplicationDocumentParams) (gen.DownloadApplicationDocumentRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, name, err := h.download(ctx, request.AuthenticatedUser(ctx).ID, int64(params.ApplicationNumber), int64(params.DocumentId))
	if err != nil {
		return nil, err
	}
	filename := path.Base(strings.ReplaceAll(name, `\`, "/"))
	return &gen.DownloadApplicationDocumentOKHeaders{
		CacheControl:       "no-store",
		ContentDisposition: mime.FormatMediaType("attachment", map[string]string{"filename": filename}),
		Response:           gen.DownloadApplicationDocumentOK{Data: body},
	}, nil
}
