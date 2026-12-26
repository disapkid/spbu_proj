package submit_application_draft_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"spbu_proj/internal/api/internal/apitest"
	handler "spbu_proj/internal/api/submit_application_draft"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).SubmitApplicationDraft(ctx, nil); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestSubmitOnceAndReadInHistory(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	const payload = `{"revision":"","title":"  Учебный год  ","achievements":[
        {"categoryCode":"1005","description":"Первое","links":["https://example.org","1-2.3"],"documentIds":[],"fileCount":0},
        {"categoryCode":"1025","description":"Второе","links":[],"documentIds":[],"fileCount":1}]}`
	draft := apitest.Decode[gen.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", payload, 200, apitest.Evidence{Name: "scan.JPG", Body: "\xff\xd8\xffscan"}))
	apitest.SubmitDraft(t, server, "", draft.Revision, 401)
	apitest.SubmitDraft(t, server, "admin-token", draft.Revision, 409)
	apitest.SubmitDraft(t, server, "bob-token", draft.Revision, 409)
	apitest.SubmitDraft(t, server, "alice-token", "", 400)
	apitest.SubmitDraft(t, server, "alice-token", "stale", 409)
	app := apitest.Decode[gen.Application](t, apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 200))
	if app.Title.Or("") != "Учебный год" || app.Revision == "" || app.ID < 1 || app.Status != "submitted" || len(app.Achievements) != 2 || !reflect.DeepEqual(app.Achievements, draft.Achievements) || len(objects) != 1 {
		t.Fatalf("unexpected submission: %+v", app)
	}
	apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 409)
	apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 204)
	for _, token := range []string{"admin-token", "alice-token"} {
		list := apitest.Decode[[]gen.Application](t, apitest.Send(t, server, "GET", "/api/v1/applications?filter=submitted", token, "", nil, 200))
		want := app
		if token == "admin-token" {
			want.Title = gen.OptString{}
		}
		if len(list) != 1 || !reflect.DeepEqual(list[0], want) {
			t.Fatalf("unexpected list for %s: %+v", token, list)
		}
	}
	adminPath := fmt.Sprintf("/api/v1/admin/applications/%d/status", app.ID)
	updated := apitest.Decode[gen.Application](t, apitest.Send(t, server, "PATCH", adminPath, "admin-token", "application/json", strings.NewReader(`{"status":"approved"}`), 200))
	if updated.Title.IsSet() || updated.AuthorName != "Алиса Иванова" || updated.Status != "approved" || !reflect.DeepEqual(updated.Achievements, app.Achievements) {
		t.Fatalf("status update lost evidence: %+v", updated)
	}
}

func TestIncompleteDraftSurvivesFailedSubmission(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const payload = `{"revision":"","title":"  Учебный год  ","achievements":[
        {"categoryCode":"1005","description":"Есть ссылка","links":["123"],"documentIds":[],"fileCount":0},
        {"categoryCode":"10051","description":"Нет подтверждения","links":[" "],"documentIds":[],"fileCount":0}]}`
	draft := apitest.Decode[gen.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", payload, 200))
	apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 400)
	got := apitest.Decode[gen.ApplicationDraft](t, apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 200))
	if !reflect.DeepEqual(got, draft) {
		t.Fatal("invalid submission modified draft")
	}
}

func TestTitleRequiredOnlyAtSubmission(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const form = `{"revision":"%s","title":%q,"achievements":[{"categoryCode":"1005","description":"Пример","links":["123"],"documentIds":[],"fileCount":0}]}`
	draft := apitest.Decode[gen.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", fmt.Sprintf(form, "", " \t "), 200))
	if draft.Title != "" {
		t.Fatal("blank title not normalized")
	}
	apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 400)
	apitest.PutDraft(t, server, "alice-token", fmt.Sprintf(form, draft.Revision, "one\ntwo"), 400)
	next := apitest.Decode[gen.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", fmt.Sprintf(form, draft.Revision, "  Семестр  "), 200))
	got := apitest.Decode[gen.ApplicationDraft](t, apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 200))
	if got.Title != "Семестр" || got.Revision == draft.Revision || !reflect.DeepEqual(got, next) {
		t.Fatal("title change not preserved")
	}
	apitest.SubmitDraft(t, server, "alice-token", next.Revision, 200)
}
