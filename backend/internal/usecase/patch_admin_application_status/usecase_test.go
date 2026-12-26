package patch_admin_application_status

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

func TestPatchAdminApplicationStatus(t *testing.T) {
	want := application.Application{ID: 42, Status: application.OnWork}
	repoErr := errors.New("db failed")

	for _, tc := range []struct {
		name            string
		authenticatedID string
		status          application.Status
		profile         user.Profile
		profileErr      error
		updateErr       error
		wantErr         error
		expectUpdateHit bool
	}{
		{
			name:            "admin success",
			authenticatedID: "admin-1",
			status:          application.OnWork,
			profile:         user.Profile{ID: "admin-1", Role: "admin"},
			expectUpdateHit: true,
		},
		{
			name:            "empty authenticated id",
			authenticatedID: "",
			status:          application.OnWork,
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "invalid status",
			authenticatedID: "admin-1",
			status:          application.Status("unknown"),
			wantErr:         domainerrors.ErrInvalidStatus,
		},
		{
			name:            "non admin role",
			authenticatedID: "alice",
			status:          application.OnWork,
			profile:         user.Profile{ID: "alice", Role: "teacher"},
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "missing profile treated as forbidden",
			authenticatedID: "missing",
			status:          application.OnWork,
			profileErr:      domainerrors.ErrProfileNotFound,
			wantErr:         domainerrors.ErrAdminForbidden,
		},
		{
			name:            "profile lookup error propagates",
			authenticatedID: "admin-1",
			status:          application.OnWork,
			profileErr:      repoErr,
			wantErr:         repoErr,
		},
		{
			name:            "invalid transition propagates",
			authenticatedID: "admin-1",
			status:          application.Submitted,
			profile:         user.Profile{ID: "admin-1", Role: "admin"},
			updateErr:       domainerrors.ErrInvalidStatusTransition,
			wantErr:         domainerrors.ErrInvalidStatusTransition,
			expectUpdateHit: true,
		},
		{
			name:            "not found propagates",
			authenticatedID: "admin-1",
			status:          application.Rejected,
			profile:         user.Profile{ID: "admin-1", Role: "admin"},
			updateErr:       domainerrors.ErrApplicationNotFound,
			wantErr:         domainerrors.ErrApplicationNotFound,
			expectUpdateHit: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			updateCalled := false
			repo := stubRepo{
				profile: func(gotCtx context.Context, userID string) (user.Profile, error) {
					if gotCtx != ctx || userID != tc.authenticatedID {
						t.Fatalf("unexpected profile lookup for %q", userID)
					}
					return tc.profile, tc.profileErr
				},
				update: func(gotCtx context.Context, reviewerID string, id int64, status application.Status, revision string) (application.Application, error) {
					updateCalled = true
					if gotCtx != ctx || reviewerID != tc.authenticatedID || id != 42 || status != tc.status || revision != "v1" {
						t.Fatalf("unexpected update arguments: %q, %d, %q, %q", reviewerID, id, status, revision)
					}
					if tc.updateErr != nil {
						return application.Application{}, tc.updateErr
					}
					return want, nil
				},
			}
			got, err := New(repo).PatchAdminApplicationStatus(ctx, tc.authenticatedID, 42, tc.status, "v1")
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
	if _, err := New(nil).PatchAdminApplicationStatus(ctx, "admin-1", 42, application.OnWork, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
