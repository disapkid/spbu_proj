package get_application_list_required

import (
	"context"
	"errors"
	"reflect"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type repositoryFunc func(context.Context, string, model.Status) ([]model.Application, error)

func (f repositoryFunc) List(ctx context.Context, userID string, status model.Status) ([]model.Application, error) {
	return f(ctx, userID, status)
}

func TestGetApplicationList(t *testing.T) {
	want := []model.Application{{ID: 42, Status: model.OnWork}}
	repoErr := errors.New("list failed")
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
			repo := repositoryFunc(func(gotCtx context.Context, userID string, status model.Status) ([]model.Application, error) {
				if tc.authenticatedID != "alice" || userID != "alice" || gotCtx != ctx {
					t.Fatalf("unexpected repository call for user %q", userID)
				}
				if status != model.OnWork {
					t.Fatalf("unexpected status: %q", status)
				}
				if tc.repositoryError != nil {
					return nil, tc.repositoryError
				}
				return want, nil
			})
			got, err := New(repo).GetApplicationList(ctx, model.UserAccess{
				AuthenticatedID: tc.authenticatedID,
				RequestedID:     "alice",
			}, model.OnWork)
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
	if _, err := New(nil).GetApplicationList(ctx, access, model.OnWork); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
