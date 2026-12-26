package download_achievement_document

import (
	"bytes"
	"mime"
	"path"
	"strings"

	gen "spbu_proj/internal/generated"
)

func documentResponse(body []byte, name string) *gen.DownloadAchievementDocumentOKHeaders {
	filename := path.Base(strings.ReplaceAll(name, `\`, "/"))
	return &gen.DownloadAchievementDocumentOKHeaders{
		CacheControl:       "no-store",
		ContentDisposition: mime.FormatMediaType("attachment", map[string]string{"filename": filename}),
		Response:           gen.DownloadAchievementDocumentOK{Data: bytes.NewReader(body)},
	}
}
