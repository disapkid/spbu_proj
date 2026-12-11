package patch_application

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func TestPatchApplicationPassesOnlySuppliedFields(t *testing.T) {
	handler := New(func(_ context.Context, access model.UserAccess, id int64, changes model.Changes) (model.Application, error) {
		if access != (model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}) ||
			id != 42 || changes.Title == nil || *changes.Title != "Title" || changes.Summary != nil {
			t.Fatalf("unexpected arguments: %+v, %d, %+v", access, id, changes)
		}
		return model.Application{ID: id, Fields: model.Fields{Title: *changes.Title}}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), model.SessionUser{ID: "alice"})
	res, err := handler.PatchApplication(ctx,
		&gen.ApplicationPatch{Title: gen.NewOptApplicationTitle(" Title ")},
		gen.PatchApplicationParams{UserId: "alice", ApplicationNumber: 42})
	result, ok := res.(*gen.Application)
	if err != nil || !ok || result.ID != 42 || result.Title != "Title" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestPatchApplicationRejectsInvalidFields(t *testing.T) {
	handler := New(func(context.Context, model.UserAccess, int64, model.Changes) (model.Application, error) {
		t.Fatal("invalid fields reached the use case")
		return model.Application{}, nil
	})
	for _, tc := range []struct {
		body gen.ApplicationPatch
		want error
	}{
		{gen.ApplicationPatch{}, domainerrors.ErrNoChanges},
		{gen.ApplicationPatch{Title: gen.NewOptApplicationTitle(" ")}, domainerrors.ErrEmptyTitle},
		{gen.ApplicationPatch{Summary: gen.NewOptApplicationSummary(" ")}, domainerrors.ErrEmptySummary},
	} {
		res, err := handler.PatchApplication(t.Context(), &tc.body, gen.PatchApplicationParams{ApplicationNumber: 42})
		if res != nil || !errors.Is(err, tc.want) {
			t.Fatalf("expected %v, got %v, %v", tc.want, res, err)
		}
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).PatchApplication(ctx, &gen.ApplicationPatch{}, gen.PatchApplicationParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
