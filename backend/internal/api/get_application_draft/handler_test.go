package get_application_draft_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	handler "spbu_proj/internal/api/get_application_draft"
	"spbu_proj/internal/api/internal/apitest"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).GetApplicationDraft(ctx); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestPrivateDraft(t *testing.T) {
	server, db, _ := apitest.NewServer(t, "../../../migrations")
	read := func(token string, want int) gen.ApplicationDraft {
		res := apitest.Send(t, server, "GET", apitest.DraftPath, token, "", nil, want)
		if want != 200 {
			return gen.ApplicationDraft{}
		}
		if res.Header().Get("Cache-Control") != "no-store" {
			t.Error("draft must not be cached")
		}
		return apitest.Decode[gen.ApplicationDraft](t, res)
	}
	read("", 401)
	read("alice-token", 204)
	created := apitest.DraftWithDocument(t, server)
	if got := read("alice-token", 200); got.Status != "draft" || got.Revision == "" || !reflect.DeepEqual(got, created) {
		t.Fatalf("unexpected draft: %+v", got)
	}
	read("bob-token", 204)
	read("admin-token", 409)
	var id int64
	if err := db.QueryRow("SELECT id FROM applications WHERE status = 'draft'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/admin/applications/%d/status", id)
	apitest.Send(t, server, "PATCH", path, "admin-token", "application/json", strings.NewReader(`{"status":"approved"}`), 404)
	apitest.Send(t, server, "GET", "/api/v1/applications?filter=draft", "admin-token", "", nil, 400)
	for _, token := range []string{"admin-token", "alice-token"} {
		res := apitest.Send(t, server, "GET", "/api/v1/applications?filter=", token, "", nil, 200)
		if res.Body.String() != "[]" {
			t.Fatalf("draft appeared in history: %s", res.Body)
		}
	}
}
