package submit_application_draft

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

func TestSubmitChecksProfile(t *testing.T) {
	for _, tc := range []struct {
		name, role string
		err, want  error
	}{
		{"missing profile", "", domainerrors.ErrProfileNotFound, domainerrors.ErrMissingProfile},
		{"admin", "admin", nil, domainerrors.ErrAdminCannotSubmit},
		{"canceled after reading profile", "", nil, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			repo := testRepository{profile: func(context.Context, string) (user.Profile, error) {
				if tc.want == context.Canceled {
					cancel()
				}
				return user.Profile{Role: tc.role}, tc.err
			}}
			if _, err := New(repo).Submit(ctx, "alice", "v1"); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSubmitRequiresCurrentCompleteDraft(t *testing.T) {
	valid := application.Achievement{CategoryCode: "10051", Description: " Лекция ", Links: []string{"123"}}
	for _, tc := range []struct {
		name, revision string
		achievements   []application.Achievement
		want           error
	}{
		{"empty revision", "", nil, domainerrors.ErrDraftConflict},
		{"stale revision", "v0", []application.Achievement{valid}, domainerrors.ErrDraftConflict},
		{"no achievements", "v1", nil, domainerrors.ErrNoAchievements},
		{"missing evidence", "v1", []application.Achievement{valid, {CategoryCode: "10053", Description: "Семинар"}}, domainerrors.ErrMissingEvidence},
		{"canceled before submit", "v1", []application.Achievement{valid}, context.Canceled},
		{"valid", "v1", []application.Achievement{valid}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			repo := testRepository{
				profile: func(context.Context, string) (user.Profile, error) { return user.Profile{}, nil },
				load: func(_ context.Context, id string) (application.Draft, error) {
					if id != "alice" {
						t.Fatalf("requested user %q", id)
					}
					if tc.want == context.Canceled {
						cancel()
					}
					return application.Draft{Revision: "v1", Title: "Занятия", Achievements: tc.achievements}, nil
				},
				submit: func(_ context.Context, id, revision string) (application.Application, error) {
					if tc.want != nil || id != "alice" || revision != "v1" {
						t.Fatalf("unexpected submit %q %q", id, revision)
					}
					return application.Application{ID: 42}, nil
				},
			}
			got, err := New(repo).Submit(ctx, "alice", tc.revision)
			if !errors.Is(err, tc.want) || tc.want == nil && got.ID != 42 {
				t.Fatalf("got %+v, %v, want %v", got, err, tc.want)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).Submit(ctx, "alice", "v1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}
