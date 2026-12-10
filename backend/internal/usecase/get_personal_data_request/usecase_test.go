package get_personal_data_request

import (
	"context"
	"errors"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type repositoryFunc func(context.Context, string) (model.Profile, error)

func (f repositoryFunc) Profile(ctx context.Context, userID string) (model.Profile, error) {
	return f(ctx, userID)
}

func TestGetPersonalData(t *testing.T) {
	want := model.Profile{ID: "alice", Name: "Алиса"}
	repoErr := domainerrors.ErrProfileNotFound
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
			repo := repositoryFunc(func(gotCtx context.Context, userID string) (model.Profile, error) {
				if tc.authenticatedID != "alice" || userID != "alice" || gotCtx != ctx {
					t.Fatalf("unexpected repository call for user %q", userID)
				}
				if tc.repositoryError != nil {
					return model.Profile{}, tc.repositoryError
				}
				return want, nil
			})
			got, err := New(repo).GetPersonalData(ctx, model.UserAccess{
				AuthenticatedID: tc.authenticatedID,
				RequestedID:     "alice",
			})
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("got error %v, want %v", err, tc.wantError)
			}
			if err == nil && got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestUseCaseStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	access := model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil).GetPersonalData(ctx, access); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
