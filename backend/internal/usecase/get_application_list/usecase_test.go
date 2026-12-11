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
	profile func(context.Context, string) (model.Profile, error)
	list    func(context.Context, string, model.Status) ([]model.Application, error)
	listAll func(context.Context, model.Status) ([]model.Application, error)
}

func (s stubRepo) Profile(ctx context.Context, userID string) (model.Profile, error) {
	return s.profile(ctx, userID)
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
		profile         model.Profile
		profileErr      error
		listErr         error
		listAllErr      error
		want            []model.Application
		wantError       error
	}{
		{
			name:            "teacher lists own applications",
			authenticatedID: "alice",
			requestedID:     "alice",
			role:            model.RoleTeacher,
			want:            ownWant,
		},
		{
			name:            "admin with teacher role lists own applications",
			authenticatedID: "admin",
			requestedID:     "admin",
			role:            model.RoleTeacher,
			want:            ownWant,
		},
		{
			name:            "admin lists all applications without userId",
			authenticatedID: "admin",
			requestedID:     "",
			role:            model.RoleAdmin,
			profile:         model.Profile{ID: "admin", Role: "admin"},
			want:            allWant,
		},
		{
			name:            "admin lists all applications with matching userId",
			authenticatedID: "admin",
			requestedID:     "admin",
			role:            model.RoleAdmin,
			profile:         model.Profile{ID: "admin", Role: "admin"},
			want:            allWant,
		},
		{
			name:            "admin with mismatched userId is forbidden",
			authenticatedID: "admin",
			requestedID:     "alice",
			role:            model.RoleAdmin,
			wantError:       domainerrors.ErrForbidden,
		},
		{
			name:            "teacher without userId is rejected",
			authenticatedID: "alice",
			requestedID:     "",
			role:            model.RoleTeacher,
			wantError:       domainerrors.ErrInvalidParams,
		},
		{
			name:            "non-admin requesting admin role without userId is forbidden",
			authenticatedID: "alice",
			requestedID:     "",
			role:            model.RoleAdmin,
			profile:         model.Profile{ID: "alice", Role: "teacher"},
			wantError:       domainerrors.ErrAdminForbidden,
		},
		{
			name:            "missing profile requesting admin role is forbidden",
			authenticatedID: "missing",
			requestedID:     "missing",
			role:            model.RoleAdmin,
			profileErr:      domainerrors.ErrProfileNotFound,
			wantError:       domainerrors.ErrAdminForbidden,
		},
		{
			name:            "mismatched userId is forbidden",
			authenticatedID: "bob",
			requestedID:     "alice",
			role:            model.RoleTeacher,
			wantError:       domainerrors.ErrForbidden,
		},
		{
			name:            "invalid role is rejected",
			authenticatedID: "alice",
			requestedID:     "alice",
			role:            model.Role("invalid"),
			wantError:       domainerrors.ErrInvalidParams,
		},
		{
			name:            "teacher repository error propagates",
			authenticatedID: "alice",
			requestedID:     "alice",
			role:            model.RoleTeacher,
			listErr:         repoErr,
			wantError:       repoErr,
		},
		{
			name:            "admin profile error propagates",
			authenticatedID: "admin",
			requestedID:     "admin",
			role:            model.RoleAdmin,
			profileErr:      repoErr,
			wantError:       repoErr,
		},
		{
			name:            "admin listAll error propagates",
			authenticatedID: "admin",
			requestedID:     "admin",
			role:            model.RoleAdmin,
			profile:         model.Profile{ID: "admin", Role: "admin"},
			listAllErr:      repoErr,
			wantError:       repoErr,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			repo := stubRepo{
				profile: func(gotCtx context.Context, userID string) (model.Profile, error) {
					if gotCtx != ctx || userID != tc.authenticatedID {
						t.Fatalf("unexpected profile lookup for %q", userID)
					}
					return tc.profile, tc.profileErr
				},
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
			got, err := New(repo).GetApplicationList(ctx, model.UserAccess{
				AuthenticatedID: tc.authenticatedID,
				RequestedID:     tc.requestedID,
			}, tc.role, model.OnWork)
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
	access := model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil).GetApplicationList(ctx, access, model.RoleTeacher, model.OnWork); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
