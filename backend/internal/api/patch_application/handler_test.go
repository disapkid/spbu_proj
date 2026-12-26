package patch_application

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/patch_application"
)

func TestPatchApplicationPassesOnlySuppliedFields(t *testing.T) {
	handler := New(func(_ context.Context, access user.Access, id int64, changes usecase.Changes) (application.Application, error) {
		if access != (user.Access{AuthenticatedID: "alice", RequestedID: "alice"}) ||
			id != 42 || changes.Title == nil || *changes.Title != "Title" || changes.Summary != nil {
			t.Fatalf("unexpected arguments: %+v, %d, %+v", access, id, changes)
		}
		return application.Application{ID: id, Title: *changes.Title}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "alice"})
	res, err := handler.PatchApplication(ctx,
		&gen.ApplicationPatch{Title: gen.NewOptApplicationTitle(" Title ")},
		gen.PatchApplicationParams{UserId: "alice", ApplicationNumber: 42})
	result, ok := res.(*gen.Application)
	if err != nil || !ok || result.ID != 42 || result.Title != "Title" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestPatchApplicationRejectsInvalidFields(t *testing.T) {
	handler := New(func(context.Context, user.Access, int64, usecase.Changes) (application.Application, error) {
		t.Fatal("invalid fields reached the use case")
		return application.Application{}, nil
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
