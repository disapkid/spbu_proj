package get_avatar

import (
	"context"
	"errors"
	"testing"
	"time"

	"spbu_proj/internal/domain/model"
)

func TestExpiredDeadlineStopsBeforeRepository(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	_, _, err := New(nil, nil).GetAvatar(ctx, model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

type cancelingRepository struct {
	cancel context.CancelFunc
}

func (r cancelingRepository) Avatar(_ context.Context, _ string) (*model.Avatar, error) {
	r.cancel()
	return &model.Avatar{Key: "avatar"}, nil
}

func TestCancellationAfterLookupStopsBeforeObjectStore(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, _, err := New(cancelingRepository{cancel: cancel}, nil).GetAvatar(ctx, model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
