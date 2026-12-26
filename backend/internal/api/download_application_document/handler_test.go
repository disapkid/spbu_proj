package download_application_document_test

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"testing"

	download "spbu_proj/internal/api/download_application_document"
	"spbu_proj/internal/api/internal/apitest"
	"spbu_proj/internal/generated"
)

func TestDownloadApplicationDocument(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	files := []string{"%PDF-1.7 first", "%PDF-1.7 second"}
	ct, body := apitest.ApplicationForm(t, files...)
	app := apitest.Decode[generated.Application](t, apitest.Send(t, server, "PUT", "/api/v1/applications?userId=alice", "alice-token", ct, body, 200))
	if len(app.Documents) != 2 || app.Documents[0].ID == app.Documents[1].ID {
		t.Fatal("expected distinct document IDs")
	}
	const filename = "Отчёт за год.pdf"
	apitest.ExecSQL(t, db, "UPDATE application_documents SET original_name = ? WHERE application_id = ?", filename, app.ID)
	list := apitest.Decode[[]generated.Application](t, apitest.Send(t, server, "GET", "/api/v1/applications?userId=alice&filter=", "alice-token", "", nil, 200))
	for i, doc := range app.Documents {
		if list[0].Documents[i].ID != doc.ID {
			t.Fatal("expected stable document ID in the list")
		}
		path := fmt.Sprintf("/api/v1/applications/%d/documents/%d", app.ID, doc.ID)
		for _, token := range []string{"alice-token", "admin-token"} {
			res := apitest.Send(t, server, "GET", path, token, "", nil, 200)
			kind, params, err := mime.ParseMediaType(res.Header().Get("Content-Disposition"))
			if err != nil || kind != "attachment" || params["filename"] != filename || res.Body.String() != files[i] ||
				res.Header().Get("Content-Type") != "application/octet-stream" || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("unexpected download: %v, %v", res.Header(), err)
			}
		}
		apitest.Send(t, server, "GET", path, "", "", nil, 401)
		apitest.Send(t, server, "GET", path, "bob-token", "", nil, 404)
	}
	ct, body = apitest.ApplicationForm(t)
	second := apitest.Decode[generated.Application](t, apitest.Send(t, server, "PUT", "/api/v1/applications?userId=alice", "alice-token", ct, body, 200))
	apitest.Send(t, server, "GET", fmt.Sprintf("/api/v1/applications/%d/documents/%d", second.ID, app.Documents[0].ID), "admin-token", "", nil, 404)
	apitest.Send(t, server, "GET", fmt.Sprintf("/api/v1/applications/%d/documents/999", app.ID), "alice-token", "", nil, 404)
	apitest.Send(t, server, "GET", fmt.Sprintf("/api/v1/applications/%d/documents/0", app.ID), "alice-token", "", nil, 400)
	path := fmt.Sprintf("/api/v1/applications/%d/documents/%d", app.ID, app.Documents[0].ID)
	clear(objects)
	missing := apitest.Send(t, server, "GET", path, "alice-token", "", nil, 404)
	if message := apitest.Decode[generated.Error](t, missing).Message; message != "Вложение заявки не найдено" {
		t.Fatalf("unexpected missing-file message: %q", message)
	}

	apitest.ExecSQL(t, db, "ALTER TABLE application_documents RENAME TO unavailable_documents")
	failed := apitest.Send(t, server, "GET", path, "alice-token", "", nil, 500)
	if message := apitest.Decode[generated.Error](t, failed).Message; message != "Внутренняя ошибка сервера" {
		t.Fatalf("unexpected server error message: %q", message)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := download.New(nil).DownloadApplicationDocument(ctx, generated.DownloadApplicationDocumentParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
