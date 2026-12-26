package patch_application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

func TestPatchApplication(t *testing.T) {
	title := "Уточнённая заявка"
	want := application.Application{ID: 42, Title: title}
	repoErr := domainerrors.ErrApplicationNotFound
	for _, tc := range []struct {
		name, authenticatedID      string
		repositoryError, wantError error
	}{
		{name: "success", authenticatedID: "alice"},
		{name: "forbidden", authenticatedID: "bob", wantError: domainerrors.ErrForbidden},
		{name: "repository error", authenticatedID: "alice", repositoryError: repoErr, wantError: repoErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repositoryFunc(func(gotCtx context.Context, userID string, id int64, changes Changes) (application.Application, error) {
				if tc.authenticatedID != "alice" || userID != "alice" || gotCtx != ctx {
					t.Fatalf("unexpected repository call for user %q", userID)
				}
				if id != 42 || changes.Title == nil || *changes.Title != title || changes.Summary != nil {
					t.Fatalf("unexpected patch: %d, %+v", id, changes)
				}
				if tc.repositoryError != nil {
					return application.Application{}, tc.repositoryError
				}
				return want, nil
			})
			got, err := New(repo).PatchApplication(ctx, user.Access{
				AuthenticatedID: tc.authenticatedID,
				RequestedID:     "alice",
			}, 42, Changes{Title: &title})
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("got error %v, want %v", err, tc.wantError)
			}
			if err == nil && !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestUseCaseStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	access := user.Access{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil).PatchApplication(ctx, access, 42, Changes{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
