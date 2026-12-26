package put_application_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"spbu_proj/internal/api/internal/apitest"
	handler "spbu_proj/internal/api/put_application"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).PutApplication(ctx, nil, gen.PutApplicationParams{}); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

const form = `{"revision":"%s","title":" Осень ","achievements":[{"categoryCode":"1005","description":"Новое описание","links":["123"],"documentIds":[],"fileCount":1}]}`

func TestOwnerEditsSubmittedApplicationSeparatelyFromDraft(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	original := apitest.DraftWithDocument(t, server)
	app := apitest.Decode[gen.Application](t, apitest.SubmitDraft(t, server, "alice-token", original.Revision, 200))
	draft := apitest.DraftWithDocument(t, server)
	path := fmt.Sprintf("/api/v1/applications/%d", app.ID)
	statusPath := fmt.Sprintf("/api/v1/admin/applications/%d/status", app.ID)
	file := apitest.Evidence{Name: "new.pdf", Body: "%PDF-1.7 new"}
	payload := fmt.Sprintf(form, app.Revision)

	apitest.PutContent(t, server, path, "", payload, 401, file)
	apitest.PutContent(t, server, path, "admin-token", payload, 403, file)
	apitest.PutContent(t, server, path+"?userId=alice", "bob-token", payload, 404, file)
	apitest.PutContent(t, server, "/api/v1/applications/999", "alice-token", payload, 404, file)
	apitest.PutContent(t, server, path, "alice-token", payload, 400, apitest.Evidence{Name: "bad.pdf", Body: "text"})
	for _, invalid := range []string{
		strings.Replace(payload, " Осень ", "   ", 1),
		strings.Replace(payload, "1005", "1025", 1),
		strings.Replace(payload, "Новое описание", " ", 1),
		strings.Replace(payload, "123", "bad", 1),
		strings.Replace(payload, `"documentIds":[]`, fmt.Sprintf(`"documentIds":[%d]`, draft.Achievements[0].Documents[0].ID), 1),
		strings.Replace(payload, app.Revision, "", 1),
		strings.Replace(payload, `"achievements":[`, `"achievements":[{"categoryCode":"1005","description":"Ещё","links":["123"],"documentIds":[],"fileCount":0},`, 1),
	} {
		apitest.PutContent(t, server, path, "alice-token", invalid, 400, file)
	}
	withoutEvidence := strings.Replace(strings.Replace(payload, `"fileCount":1`, `"fileCount":0`, 1), `["123"]`, "[]", 1)
	apitest.PutContent(t, server, path, "alice-token", withoutEvidence, 400)
	if len(objects) != 2 {
		t.Fatal("invalid updates changed storage")
	}

	updated := apitest.Decode[gen.Application](t, apitest.PutContent(t, server, path, "alice-token", payload, 200, file))
	if updated.ID != app.ID || updated.Title.Or("") != "Осень" || updated.Revision == app.Revision ||
		updated.Status != app.Status || !updated.Date.Equal(app.Date) || !reflect.DeepEqual(updated.Story, app.Story) {
		t.Fatal("incorrect application metadata after editing")
	}
	item := updated.Achievements[0]
	if item.Description != "Новое описание" || !reflect.DeepEqual(item.Links, []string{"123"}) ||
		len(item.Documents) != 1 || item.Documents[0].Name != file.Name || len(objects) != 2 {
		t.Fatal("update lost evidence or left an unused file")
	}
	apitest.PutContent(t, server, path, "alice-token", payload, 409, file)
	for _, token := range []string{"alice-token", "admin-token"} {
		download := fmt.Sprintf("/api/v1/achievement-documents/%d", item.Documents[0].ID)
		if apitest.Send(t, server, "GET", download, token, "", nil, 200).Body.String() != file.Body {
			t.Fatal("new document content mismatch")
		}
		previous := fmt.Sprintf("/api/v1/achievement-documents/%d", original.Achievements[0].Documents[0].ID)
		apitest.Send(t, server, "GET", previous, token, "", nil, 404)
	}
	if got := apitest.Decode[gen.ApplicationDraft](t, apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 200)); !reflect.DeepEqual(got, draft) {
		t.Fatal("editing an application changed an unrelated draft")
	}
	for _, filter := range []string{"", "submitted"} {
		res := apitest.Send(t, server, "GET", "/api/v1/applications?filter="+filter, "admin-token", "", nil, 200)
		list := apitest.Decode[[]gen.Application](t, res)
		if len(list) != 1 || list[0].AuthorName != "Алиса Иванова" || list[0].Title.IsSet() ||
			strings.Contains(res.Body.String(), `"title"`) || strings.Contains(res.Body.String(), "Осень") {
			t.Fatal("admin must see the author without the private title")
		}
	}

	approve := func(revision string, want int) {
		body := fmt.Sprintf(`{"status":"approved","revision":%q}`, revision)
		res := apitest.Send(t, server, "PATCH", statusPath, "admin-token", "application/json", strings.NewReader(body), want)
		if strings.Contains(res.Body.String(), `"title"`) {
			t.Fatal("admin received a private title")
		}
	}
	approve(app.Revision, 409)
	approve(updated.Revision, 200)
	apitest.PutContent(t, server, path, "alice-token", fmt.Sprintf(form, updated.Revision), 409, file)
	got := apitest.Decode[[]gen.Application](t, apitest.Send(t, server, "GET", "/api/v1/applications?filter=approved", "alice-token", "", nil, 200))
	if len(got) != 1 || got[0].Title != updated.Title || !reflect.DeepEqual(got[0].Achievements, updated.Achievements) || len(objects) != 2 {
		t.Fatal("approved application or documents changed")
	}
}

func TestEditDuringReviewAndAfterRejection(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	app := apitest.SubmitWithLink(t, server, "alice-token")
	path := fmt.Sprintf("/api/v1/applications/%d", app.ID)
	adminPath := fmt.Sprintf("/api/v1/admin/applications/%d/status", app.ID)
	for _, status := range []string{"on_work", "rejected"} {
		body := fmt.Sprintf(`{"status":%q,"revision":%q}`, status, app.Revision)
		apitest.Send(t, server, "PATCH", adminPath, "admin-token", "application/json", strings.NewReader(body), 200)
		file := apitest.Evidence{Name: status + ".pdf", Body: "%PDF-1.7 new"}
		payload := strings.Replace(fmt.Sprintf(form, app.Revision), `["123"]`, "[]", 1)
		app = apitest.Decode[gen.Application](t, apitest.PutContent(t, server, path, "alice-token", payload, 200, file))
		if string(app.Status) != status || len(objects) != 1 || app.Achievements[0].Documents[0].Name != file.Name {
			t.Fatal("editing reset status or failed to replace the file")
		}
	}
}

func TestEditFailureRollsBackDocumentsAndTitle(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	original := apitest.DraftWithDocument(t, server)
	app := apitest.Decode[gen.Application](t, apitest.SubmitDraft(t, server, "alice-token", original.Revision, 200))
	apitest.ExecSQL(t, db, `CREATE TRIGGER fail_update BEFORE INSERT ON achievement_documents
		BEGIN SELECT RAISE(ABORT, 'test metadata failure'); END`)
	apitest.PutContent(t, server, fmt.Sprintf("/api/v1/applications/%d", app.ID), "alice-token", fmt.Sprintf(form, app.Revision), 500,
		apitest.Evidence{Name: "new.pdf", Body: "%PDF-1.7 new"})
	got := apitest.Decode[[]gen.Application](t, apitest.Send(t, server, "GET", "/api/v1/applications?filter=", "alice-token", "", nil, 200))
	if len(objects) != 1 || !reflect.DeepEqual(got, []gen.Application{app}) {
		t.Fatal("failed edit was not rolled back")
	}
	path := fmt.Sprintf("/api/v1/achievement-documents/%d", original.Achievements[0].Documents[0].ID)
	apitest.Send(t, server, "GET", path, "alice-token", "", nil, 200)
}
