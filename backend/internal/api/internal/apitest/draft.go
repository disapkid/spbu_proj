package apitest

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"spbu_proj/internal/generated"
)

const DraftPath = "/api/v1/application-draft"

type Evidence struct {
	Name, Body string
}

func PutDraft(t *testing.T, server http.Handler, token, payload string, want int, files ...Evidence) *httptest.ResponseRecorder {
	t.Helper()
	return PutContent(t, server, DraftPath, token, payload, want, files...)
}

func PutContent(t *testing.T, server http.Handler, path, token, payload string, want int, files ...Evidence) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("payload", payload); err != nil {
		t.Fatal(err)
	}
	for _, doc := range files {
		part, err := w.CreateFormFile("documents", doc.Name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, doc.Body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return Send(t, server, "PUT", path, token, w.FormDataContentType(), &body, want)
}

func DraftWithDocument(t *testing.T, server http.Handler) generated.ApplicationDraft {
	t.Helper()
	const payload = `{"revision":"","title":"Моя заявка","achievements":[{"categoryCode":"1005","description":"Пример","links":[],"documentIds":[],"fileCount":1}]}`
	return Decode[generated.ApplicationDraft](t, PutDraft(t, server, "alice-token", payload, 200,
		Evidence{Name: "Отчёт.pdf", Body: "%PDF-1.7 example"}))
}

func SubmitDraft(t *testing.T, server http.Handler, token, revision string, want int) *httptest.ResponseRecorder {
	t.Helper()
	body := fmt.Sprintf(`{"revision":%q}`, revision)
	return Send(t, server, "POST", DraftPath+"/submit", token, "application/json", strings.NewReader(body), want)
}

func SubmitWithLink(t *testing.T, server http.Handler, token string) generated.Application {
	t.Helper()
	const payload = `{"revision":"","title":"Моя заявка","achievements":[{"categoryCode":"1005","description":"Пример","links":["123"],"documentIds":[],"fileCount":0}]}`
	draft := Decode[generated.ApplicationDraft](t, PutDraft(t, server, token, payload, 200))
	return Decode[generated.Application](t, SubmitDraft(t, server, token, draft.Revision, 200))
}
