package download_application_document

import (
	"io"
	"mime"
	"path"
	"strings"

	gen "spbu_proj/internal/generated"
)

func documentResponse(body io.Reader, name string) *gen.DownloadApplicationDocumentOKHeaders {
	filename := path.Base(strings.ReplaceAll(name, `\`, "/"))
	return &gen.DownloadApplicationDocumentOKHeaders{
		CacheControl:       "no-store",
		ContentDisposition: mime.FormatMediaType("attachment", map[string]string{"filename": filename}),
		Response:           gen.DownloadApplicationDocumentOK{Data: body},
	}
}
