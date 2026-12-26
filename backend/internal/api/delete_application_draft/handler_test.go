package delete_application_draft_test

import (
	"context"
	"errors"
	"testing"

	handler "spbu_proj/internal/api/delete_application_draft"
	"spbu_proj/internal/api/internal/apitest"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).DeleteApplicationDraft(ctx, gen.DeleteApplicationDraftParams{}); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestDeleteRequiresMatchingOwnerAndRevision(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	draft := apitest.DraftWithDocument(t, server)
	path := apitest.DraftPath + "?revision=" + draft.Revision
	apitest.Send(t, server, "DELETE", path, "", "", nil, 401)
	apitest.Send(t, server, "DELETE", apitest.DraftPath, "alice-token", "", nil, 400)
	apitest.Send(t, server, "DELETE", path, "bob-token", "", nil, 409)
	apitest.Send(t, server, "DELETE", path, "admin-token", "", nil, 409)
	apitest.Send(t, server, "DELETE", path+"old", "alice-token", "", nil, 409)
	if len(objects) != 1 {
		t.Fatal("failed delete removed a stored document")
	}
	apitest.Send(t, server, "DELETE", path, "alice-token", "", nil, 204)
	if len(objects) != 0 {
		t.Fatal("deleted draft left a stored document")
	}
	apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 204)
	apitest.Send(t, server, "DELETE", path, "alice-token", "", nil, 409)
}
