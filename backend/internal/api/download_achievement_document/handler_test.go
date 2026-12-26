package download_achievement_document_test

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"testing"

	handler "spbu_proj/internal/api/download_achievement_document"
	"spbu_proj/internal/api/internal/apitest"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).DownloadAchievementDocument(ctx, gen.DownloadAchievementDocumentParams{}); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestAccessBeforeAndAfterSubmission(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	draft := apitest.DraftWithDocument(t, server)
	doc := draft.Achievements[0].Documents[0]
	path := fmt.Sprintf("/api/v1/achievement-documents/%d", doc.ID)
	download := func(token string, want int) {
		res := apitest.Send(t, server, "GET", path, token, "", nil, want)
		if want != 200 {
			return
		}
		kind, params, err := mime.ParseMediaType(res.Header().Get("Content-Disposition"))
		if err != nil || kind != "attachment" || params["filename"] != "Отчёт.pdf" || res.Body.String() != "%PDF-1.7 example" ||
			res.Header().Get("Cache-Control") != "no-store" || res.Header().Get("Content-Type") != "application/octet-stream" {
			t.Fatalf("unexpected document: %v %s", res.Header(), res.Body)
		}
	}
	download("", 401)
	download("alice-token", 200)
	download("bob-token", 404)
	download("admin-token", 404)
	apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 200)
	download("alice-token", 200)
	download("bob-token", 404)
	download("admin-token", 200)
	apitest.Send(t, server, "GET", "/api/v1/achievement-documents/0", "alice-token", "", nil, 400)
	apitest.Send(t, server, "GET", "/api/v1/achievement-documents/999", "alice-token", "", nil, 404)
	clear(objects)
	download("alice-token", 404)
	apitest.ExecSQL(t, db, "ALTER TABLE achievement_documents RENAME TO unavailable_documents")
	failed := apitest.Send(t, server, "GET", path, "alice-token", "", nil, 500)
	if message := apitest.Decode[gen.Error](t, failed).Message; message != "Внутренняя ошибка сервера" {
		t.Fatalf("unexpected database error response: %q", message)
	}
}

func TestIncompleteObjectIsNotASuccessfulDownload(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	draft := apitest.DraftWithDocument(t, server)
	doc := draft.Achievements[0].Documents[0]
	path := fmt.Sprintf("/api/v1/achievement-documents/%d", doc.ID)
	for key, object := range objects {
		object.Content = "partial"
		objects[key] = object
	}
	res := apitest.Send(t, server, "GET", path, "alice-token", "", nil, 500)
	if res.Header().Get("Content-Disposition") != "" || apitest.Decode[gen.Error](t, res).Message != "Внутренняя ошибка сервера" {
		t.Fatalf("expected only a generic error, got %v %s", res.Header(), res.Body)
	}
}
