package get_application_list

import (
	"context"
	"errors"
	"reflect"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type stubRepo struct {
	list    func(context.Context, string, model.Status) ([]model.Application, error)
	listAll func(context.Context, model.Status) ([]model.Application, error)
}

func (s stubRepo) List(ctx context.Context, userID string, status model.Status) ([]model.Application, error) {
	return s.list(ctx, userID, status)
}

func (s stubRepo) ListAll(ctx context.Context, status model.Status) ([]model.Application, error) {
	return s.listAll(ctx, status)
}

func TestGetApplicationList(t *testing.T) {
	ownWant := []model.Application{{ID: 42, Status: model.OnWork}}
	allWant := []model.Application{{ID: 43, Status: model.OnWork}, {ID: 42, Status: model.OnWork}}
	repoErr := errors.New("list failed")

	for _, tc := range []struct {
		name            string
		authenticatedID string
		requestedID     string
		role            model.Role
		listErr         error
		listAllErr      error
		want            []model.Application
		wantError       error
	}{
		{name: "teacher", authenticatedID: "alice", role: model.RoleTeacher, want: ownWant},
		{name: "teacher with matching userId", authenticatedID: "alice", requestedID: "alice", role: model.RoleTeacher, want: ownWant},
		{name: "unassigned role", authenticatedID: "alice", want: ownWant},
		{name: "legacy role", authenticatedID: "alice", role: "Доцент", want: ownWant},
		{name: "admin", authenticatedID: "admin", role: model.RoleAdmin, want: allWant},
		{name: "admin with matching userId", authenticatedID: "admin", requestedID: "admin", role: model.RoleAdmin, want: allWant},
		{name: "no authenticated user", role: model.RoleAdmin, wantError: domainerrors.ErrUnauthorized},
		{name: "teacher with mismatched userId", authenticatedID: "alice", requestedID: "bob", role: model.RoleTeacher, wantError: domainerrors.ErrForbidden},
		{name: "admin with mismatched userId", authenticatedID: "admin", requestedID: "bob", role: model.RoleAdmin, wantError: domainerrors.ErrForbidden},
		{name: "teacher repository error", authenticatedID: "alice", role: model.RoleTeacher, listErr: repoErr, wantError: repoErr},
		{name: "admin repository error", authenticatedID: "admin", role: model.RoleAdmin, listAllErr: repoErr, wantError: repoErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			repo := stubRepo{
				list: func(gotCtx context.Context, userID string, status model.Status) ([]model.Application, error) {
					if gotCtx != ctx || userID != tc.authenticatedID || status != model.OnWork {
						t.Fatalf("unexpected List call: %q, %q", userID, status)
					}
					if tc.listErr != nil {
						return nil, tc.listErr
					}
					return ownWant, nil
				},
				listAll: func(gotCtx context.Context, status model.Status) ([]model.Application, error) {
					if gotCtx != ctx || status != model.OnWork {
						t.Fatalf("unexpected ListAll call: %q", status)
					}
					if tc.listAllErr != nil {
						return nil, tc.listAllErr
					}
					return allWant, nil
				},
			}
			got, err := New(repo).GetApplicationList(ctx, model.SessionUser{ID: tc.authenticatedID, Role: tc.role}, tc.requestedID, model.OnWork)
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
	user := model.SessionUser{ID: "alice", Role: model.RoleTeacher}
	if _, err := New(nil).GetApplicationList(ctx, user, "", model.OnWork); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
