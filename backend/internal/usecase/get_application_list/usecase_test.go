package get_application_list

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

func TestGetApplicationList(t *testing.T) {
	ownWant := []application.Application{{ID: 42, Status: application.OnWork}}
	allWant := []application.Application{{ID: 43, Status: application.OnWork}, {ID: 42, Status: application.OnWork}}
	repoErr := errors.New("list failed")

	for _, tc := range []struct {
		name            string
		authenticatedID string
		requestedID     string
		role            user.Role
		listErr         error
		listAllErr      error
		want            []application.Application
		wantError       error
	}{
		{name: "teacher", authenticatedID: "alice", role: user.RoleTeacher, want: ownWant},
		{name: "teacher with matching userId", authenticatedID: "alice", requestedID: "alice", role: user.RoleTeacher, want: ownWant},
		{name: "unassigned role", authenticatedID: "alice", want: ownWant},
		{name: "legacy role", authenticatedID: "alice", role: "Доцент", want: ownWant},
		{name: "admin", authenticatedID: "admin", role: user.RoleAdmin, want: allWant},
		{name: "admin with matching userId", authenticatedID: "admin", requestedID: "admin", role: user.RoleAdmin, want: allWant},
		{name: "no authenticated user", role: user.RoleAdmin, wantError: domainerrors.ErrUnauthorized},
		{name: "teacher with mismatched userId", authenticatedID: "alice", requestedID: "bob", role: user.RoleTeacher, wantError: domainerrors.ErrForbidden},
		{name: "admin with mismatched userId", authenticatedID: "admin", requestedID: "bob", role: user.RoleAdmin, wantError: domainerrors.ErrForbidden},
		{name: "teacher repository error", authenticatedID: "alice", role: user.RoleTeacher, listErr: repoErr, wantError: repoErr},
		{name: "admin repository error", authenticatedID: "admin", role: user.RoleAdmin, listAllErr: repoErr, wantError: repoErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			repo := stubRepo{
				list: func(gotCtx context.Context, userID string, status application.Status) ([]application.Application, error) {
					if gotCtx != ctx || userID != tc.authenticatedID || status != application.OnWork {
						t.Fatalf("unexpected List call: %q, %q", userID, status)
					}
					if tc.listErr != nil {
						return nil, tc.listErr
					}
					return ownWant, nil
				},
				listAll: func(gotCtx context.Context, status application.Status) ([]application.Application, error) {
					if gotCtx != ctx || status != application.OnWork {
						t.Fatalf("unexpected ListAll call: %q", status)
					}
					if tc.listAllErr != nil {
						return nil, tc.listAllErr
					}
					return allWant, nil
				},
			}
			got, err := New(repo).GetApplicationList(ctx, user.SessionUser{ID: tc.authenticatedID, Role: tc.role}, tc.requestedID, application.OnWork)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("got error %v, want %v", err, tc.wantError)
			}
			if err == nil && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestUseCaseStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	actor := user.SessionUser{ID: "alice", Role: user.RoleTeacher}
	if _, err := New(nil).GetApplicationList(ctx, actor, "", application.OnWork); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
