package register

import (
	"context"
	"errors"
	"testing"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"

	domainerrors "spbu_proj/internal/domain/errors"
)

func TestRegisterPassesPasswordHashAndReturnsSavedID(t *testing.T) {
	fields := Fields{Login: "alice", Name: "Алиса", Surname: "Иванова", NotificationEmail: "alice@example.org"}
	const password = "test-password"
	var savedID string
	repo := repositoryFunc(func(ctx context.Context, id string, gotFields Fields, hash string) error {
		if ctx != t.Context() || id == "" || gotFields != fields {
			t.Fatal("unexpected account data")
		}
		if match, err := argon2id.ComparePasswordAndHash(password, hash); err != nil || !match {
			t.Fatalf("repository must receive a matching Argon2id hash: %v", err)
		}
		savedID = id
		return nil
	})

	id, err := New(repo).Register(t.Context(), fields, password)
	parsed, parseErr := uuid.Parse(id)
	if err != nil || parseErr != nil || parsed.Version() != 4 || parsed.String() != id || id != savedID {
		t.Fatalf("expected saved ID, got %q and %v", id, err)
	}
}

func TestRegisterPropagatesLoginConflict(t *testing.T) {
	repo := repositoryFunc(func(context.Context, string, Fields, string) error {
		return domainerrors.ErrLoginTaken
	})
	if id, err := New(repo).Register(t.Context(), Fields{Login: "alice"}, "test-password"); id != "" || !errors.Is(err, domainerrors.ErrLoginTaken) {
		t.Fatalf("expected conflict, got %q and %v", id, err)
	}
}

func TestCanceledRegistrationSkipsRepository(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).Register(ctx, Fields{}, "test-password"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want canceled context", err)
	}
}
