package put_application_draft

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/usecase/internal/drafts"
)

func TestSaveRequiresOnePossiblyIncompleteAchievement(t *testing.T) {
	if _, err := New(nil, nil).Save(t.Context(), "alice", application.Draft{}, nil); !errors.Is(err, domainerrors.ErrNoAchievements) {
		t.Fatalf("empty draft: %v", err)
	}
	repo := testRepository{save: func(_ context.Context, id string, draft application.Draft) (application.Draft, []string, error) {
		if id != "alice" || draft.Revision != "" || len(draft.Achievements) != 1 {
			t.Fatalf("unexpected draft %+v for %q", draft, id)
		}
		draft.Revision = "v1"
		return draft, nil, nil
	}}
	draft := application.Draft{Achievements: []application.Achievement{{}}}
	got, err := New(repo, nil).Save(t.Context(), "alice", draft, [][]file.Upload{nil})
	if err != nil || got.Revision != "v1" {
		t.Fatalf("save incomplete draft: %+v, %v", got, err)
	}
}

func TestSaveValidatesBeforeUpload(t *testing.T) {
	doc := application.Document{ID: 1, Size: application.MaxDocumentSize}
	other := application.Document{ID: 2, Size: application.MaxDocumentSize}
	repo := testRepository{current: application.Draft{Revision: "v1", Achievements: []application.Achievement{{Documents: []application.Document{doc, other}}}}}
	uploads := [][]file.Upload{{{Size: 5<<20 + 1}}, nil}
	for _, tc := range []struct {
		name          string
		first, second application.Achievement
		want          error
	}{
		{"malformed link", application.Achievement{}, application.Achievement{Links: []string{"123", "wrong"}}, domainerrors.ErrInvalidEvidenceLink},
		{"foreign document", application.Achievement{}, application.Achievement{Documents: []application.Document{{ID: 3}}}, domainerrors.ErrInvalidDraftDocument},
		{"same document twice", application.Achievement{Documents: []application.Document{doc}}, application.Achievement{Documents: []application.Document{doc}}, domainerrors.ErrInvalidDraftDocument},
		{"combined size one byte over", application.Achievement{Documents: []application.Document{{ID: 1}}}, application.Achievement{Documents: []application.Document{{ID: 2}}}, domainerrors.ErrInvalidDocumentsSize},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draft := application.Draft{Revision: "v1", Achievements: []application.Achievement{tc.first, tc.second}}
			if _, err := New(repo, nil).Save(t.Context(), "alice", draft, uploads); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
	stale := application.Draft{Achievements: []application.Achievement{{}}}
	if _, err := New(repo, nil).Save(t.Context(), "alice", stale, [][]file.Upload{nil}); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("unexpected error for stale draft: %v", err)
	}
	if _, err := New(nil, nil).Save(t.Context(), "alice", application.Draft{}, uploads); !errors.Is(err, domainerrors.ErrInvalidRequest) {
		t.Fatalf("unexpected error for unbound files: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil, nil).Save(ctx, "alice", application.Draft{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}

func TestCombinedSizeLimit(t *testing.T) {
	docs := []application.Document{{ID: 1, Size: 10 << 20}, {ID: 2, Size: 10 << 20}}
	draft := application.Draft{Achievements: []application.Achievement{{Documents: docs}}}
	for _, size := range []int64{5<<20 - 1, 5 << 20} {
		content := draft
		if err := drafts.PrepareAchievements(&content, draft.Achievements, [][]file.Upload{{{Size: size}}}); err != nil {
			t.Fatalf("accepted size %d: %v", size, err)
		}
	}
	for _, size := range []int64{0, application.MaxDocumentSize + 1} {
		content := draft
		if err := drafts.PrepareAchievements(&content, draft.Achievements, [][]file.Upload{{{Size: size}}}); !errors.Is(err, domainerrors.ErrInvalidDocumentSize) {
			t.Fatalf("invalid size %d: %v", size, err)
		}
	}
}

func TestSaveUploadsAndCleanup(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name                     string
		failUpload, cancelUpload int
		failWrite                bool
		want                     error
	}{
		{name: "success"},
		{name: "error during second upload", failUpload: 2, want: failure},
		{name: "canceled before second upload", cancelUpload: 1, want: context.Canceled},
		{name: "canceled before save", cancelUpload: 2, want: context.Canceled},
		{name: "write failed", failWrite: true, want: domainerrors.ErrDraftConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var uploaded, deleted []string
			objects := testObjectStore{
				put: func(_ context.Context, key string, body io.Reader, size int64, mime string) error {
					data, err := io.ReadAll(body)
					if err != nil || string(data) != "abc" || size != 3 || mime != "application/pdf" || key == "" || slices.Contains(uploaded, key) {
						t.Fatalf("bad upload %q, size %d, MIME %q, err %v", key, size, mime, err)
					}
					uploaded = append(uploaded, key)
					if len(uploaded) == tc.cancelUpload {
						cancel()
					}
					if len(uploaded) == tc.failUpload {
						return failure
					}
					return nil
				},
				delete: func(cleanup context.Context, key string) error {
					if _, ok := cleanup.Deadline(); !ok || cleanup.Err() != nil {
						t.Fatal("cleanup requires its own timeout")
					}
					deleted = append(deleted, key)
					return failure
				},
			}
			retained := application.Document{ID: 1, Key: "retained", Size: 123, Name: "old.pdf"}
			repo := testRepository{
				current: application.Draft{Revision: "v1", Achievements: []application.Achievement{{Documents: []application.Document{retained, {ID: 2, Key: "removed"}}}}},
				save: func(_ context.Context, userID string, draft application.Draft) (application.Draft, []string, error) {
					if tc.failUpload > 0 || tc.cancelUpload > 0 || len(uploaded) != 2 || userID != "alice" || draft.Revision != "v1" {
						t.Fatal("unexpected write")
					}
					first, second := draft.Achievements[0], draft.Achievements[1]
					if !slices.Equal(first.Links, []string{"123"}) || len(first.Documents) != 2 || len(second.Documents) != 1 ||
						first.Documents[0] != retained || first.Documents[1].Key != uploaded[0] || second.Documents[0].Key != uploaded[1] {
						t.Fatalf("unexpected draft %+v", draft)
					}
					cancel()
					if tc.failWrite {
						return application.Draft{}, nil, domainerrors.ErrDraftConflict
					}
					draft.Revision = "v2"
					return draft, []string{"removed"}, nil
				},
			}
			draft := application.Draft{Revision: "v1", Achievements: []application.Achievement{
				{Links: []string{" ", " 123 "}, Documents: []application.Document{{ID: 1, Key: "untrusted"}}}, {},
			}}
			upload := func() file.Upload {
				return file.Upload{Name: "new.pdf", Size: 3, ContentType: "application/pdf", Body: strings.NewReader("abc")}
			}
			got, err := New(repo, objects).Save(ctx, "alice", draft, [][]file.Upload{{upload()}, {upload()}})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				if got.Revision != "v2" || !slices.Equal(deleted, []string{"removed"}) {
					t.Fatalf("bad success result %+v, deleted %v", got, deleted)
				}
			} else if !slices.Equal(uploaded, deleted) || len(uploaded) == 0 || (tc.cancelUpload > 0 && len(uploaded) != tc.cancelUpload) {
				t.Fatalf("unexpected uploads %v and cleanup %v", uploaded, deleted)
			}
		})
	}
}
