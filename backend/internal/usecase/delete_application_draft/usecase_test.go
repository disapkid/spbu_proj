package delete_application_draft

import (
	"context"
	"errors"
	"slices"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
)

func TestDeleteOnlyCleansUpCommittedChanges(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := discard(func(_ context.Context, userID, revision string) ([]string, error) {
		if userID != "alice" || revision != "current" {
			return nil, domainerrors.ErrDraftConflict
		}
		cancel()
		return []string{"first", "second"}, nil
	})
	if err := New(repo, nil).Delete(ctx, "alice", "stale"); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("stale draft: %v", err)
	}
	var removed []string
	objects := deleteObject(func(cleanup context.Context, key string) error {
		if _, ok := cleanup.Deadline(); !ok || cleanup.Err() != nil {
			t.Fatal("cleanup requires its own timeout")
		}
		removed = append(removed, key)
		return errors.New("delete failed")
	})
	if err := New(repo, objects).Delete(ctx, "alice", "current"); err != nil || !slices.Equal(removed, []string{"first", "second"}) {
		t.Fatalf("cleanup after commit: got %v, %v", removed, err)
	}
	if err := New(nil, nil).Delete(ctx, "alice", "current"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}
