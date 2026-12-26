package get_avatar

import (
	"context"
	"errors"
	"testing"
	"time"

	"spbu_proj/internal/domain/user"
)

func TestExpiredDeadlineStopsBeforeRepository(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	_, _, err := New(nil, nil).GetAvatar(ctx, user.Access{AuthenticatedID: "alice", RequestedID: "alice"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestCancellationAfterLookupStopsBeforeObjectStore(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, _, err := New(cancelingRepository{cancel: cancel}, nil).GetAvatar(ctx, user.Access{AuthenticatedID: "alice", RequestedID: "alice"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
