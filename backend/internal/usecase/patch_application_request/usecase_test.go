package patch_application_request

import (
	"context"
	"errors"
	"reflect"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type repositoryFunc func(context.Context, string, int64, model.Changes) (model.Application, error)

func (f repositoryFunc) Patch(ctx context.Context, userID string, id int64, changes model.Changes) (model.Application, error) {
	return f(ctx, userID, id, changes)
}

func TestPatchApplication(t *testing.T) {
	title := "Уточнённая заявка"
	want := model.Application{ID: 42, Fields: model.Fields{Title: title}}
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
			repo := repositoryFunc(func(gotCtx context.Context, userID string, id int64, changes model.Changes) (model.Application, error) {
				if tc.authenticatedID != "alice" || userID != "alice" || gotCtx != ctx {
					t.Fatalf("unexpected repository call for user %q", userID)
				}
				if id != 42 || changes.Title == nil || *changes.Title != title || changes.Summary != nil {
					t.Fatalf("unexpected patch: %d, %+v", id, changes)
				}
				if tc.repositoryError != nil {
					return model.Application{}, tc.repositoryError
				}
				return want, nil
			})
			got, err := New(repo).PatchApplication(ctx, model.UserAccess{
				AuthenticatedID: tc.authenticatedID,
				RequestedID:     "alice",
			}, 42, model.Changes{Title: &title})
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
	access := model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil).PatchApplication(ctx, access, 42, model.Changes{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
