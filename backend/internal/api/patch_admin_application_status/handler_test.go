package patch_admin_application_status

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

func TestPatchAdminApplicationStatusDelegatesAndMapsResponse(t *testing.T) {
	handler := New(func(_ context.Context, authenticatedID string, id int64, status application.Status) (application.Application, error) {
		if authenticatedID != "admin" || id != 42 || status != application.Rejected {
			t.Fatalf("unexpected arguments: %q, %d, %q", authenticatedID, id, status)
		}
		return application.Application{ID: id, Status: status, Title: "Title", Summary: "Summary"}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "admin"})
	res, err := handler.PatchAdminApplicationStatus(ctx,
		&gen.ApplicationStatusPatch{Status: gen.ApplicationStatusRejected},
		gen.PatchAdminApplicationStatusParams{ApplicationNumber: 42})
	result, ok := res.(*gen.Application)
	if err != nil || !ok || result.ID != 42 || result.Status != gen.ApplicationStatusRejected {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestPatchAdminApplicationStatusRejectsInvalidStatus(t *testing.T) {
	handler := New(func(context.Context, string, int64, application.Status) (application.Application, error) {
		t.Fatal("invalid status reached the use case")
		return application.Application{}, nil
	})
	res, err := handler.PatchAdminApplicationStatus(t.Context(),
		&gen.ApplicationStatusPatch{Status: "invalid"},
		gen.PatchAdminApplicationStatusParams{ApplicationNumber: 42})
	if res != nil || !errors.Is(err, domainerrors.ErrInvalidStatus) {
		t.Fatalf("expected invalid status error, got %v, %v", res, err)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).PatchAdminApplicationStatus(ctx, &gen.ApplicationStatusPatch{Status: gen.ApplicationStatusOnWork}, gen.PatchAdminApplicationStatusParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
