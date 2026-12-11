package patch_admin_application_status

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
	update  func(context.Context, string, int64, model.Status) (model.Application, error)
}

func (s stubRepo) Profile(ctx context.Context, userID string) (model.Profile, error) {
	return s.profile(ctx, userID)
}

func (s stubRepo) UpdateStatus(ctx context.Context, reviewerID string, id int64, status model.Status) (model.Application, error) {
	return s.update(ctx, reviewerID, id, status)
}

func TestPatchAdminApplicationStatus(t *testing.T) {
	want := model.Application{ID: 42, Status: model.OnWork}
	repoErr := errors.New("db failed")

	for _, tc := range []struct {
		name            string
		authenticatedID string
		status          model.Status
		profile         model.Profile
		profileErr      error
		updateErr       error
		wantErr         error
		expectUpdateHit bool
	}{
		{
			name:            "admin success",
			authenticatedID: "admin-1",
			status:          model.OnWork,
			profile:         model.Profile{ID: "admin-1", Role: "admin"},
			expectUpdateHit: true,
		},
		{
			name:            "empty authenticated id",
			authenticatedID: "",
			status:          model.OnWork,
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "invalid status",
			authenticatedID: "admin-1",
			status:          model.Status("unknown"),
			wantErr:         domainerrors.ErrInvalidStatus,
		},
		{
			name:            "non admin role",
			authenticatedID: "alice",
			status:          model.OnWork,
			profile:         model.Profile{ID: "alice", Role: "teacher"},
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "missing profile treated as forbidden",
			authenticatedID: "missing",
			status:          model.OnWork,
			profileErr:      domainerrors.ErrProfileNotFound,
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "profile lookup error propagates",
			authenticatedID: "admin-1",
			status:          model.OnWork,
			profileErr:      repoErr,
			wantErr:         repoErr,
		},
		{
			name:            "invalid transition propagates",
			authenticatedID: "admin-1",
			status:          model.Submitted,
			profile:         model.Profile{ID: "admin-1", Role: "admin"},
			updateErr:       domainerrors.ErrInvalidStatusTransition,
			wantErr:         domainerrors.ErrInvalidStatusTransition,
			expectUpdateHit: true,
		},
		{
			name:            "not found propagates",
			authenticatedID: "admin-1",
			status:          model.Rejected,
			profile:         model.Profile{ID: "admin-1", Role: "admin"},
			updateErr:       domainerrors.ErrApplicationNotFound,
			wantErr:         domainerrors.ErrApplicationNotFound,
			expectUpdateHit: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			updateCalled := false
			repo := stubRepo{
				profile: func(gotCtx context.Context, userID string) (model.Profile, error) {
					if gotCtx != ctx || userID != tc.authenticatedID {
						t.Fatalf("unexpected profile lookup for %q", userID)
					}
					return tc.profile, tc.profileErr
				},
				update: func(gotCtx context.Context, reviewerID string, id int64, status model.Status) (model.Application, error) {
					updateCalled = true
					if gotCtx != ctx || reviewerID != tc.authenticatedID || id != 42 || status != tc.status {
						t.Fatalf("unexpected update arguments: %q, %d, %q", reviewerID, id, status)
					}
					if tc.updateErr != nil {
						return model.Application{}, tc.updateErr
					}
					return want, nil
				},
			}
			got, err := New(repo).PatchAdminApplicationStatus(ctx, tc.authenticatedID, 42, tc.status)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if updateCalled != tc.expectUpdateHit {
				t.Fatalf("updateCalled = %v, want %v", updateCalled, tc.expectUpdateHit)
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
	if _, err := New(nil).PatchAdminApplicationStatus(ctx, "admin-1", 42, model.OnWork); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
