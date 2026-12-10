package register

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type repositoryFunc func(context.Context, string, model.Registration, string) error

func (f repositoryFunc) CreateAccount(ctx context.Context, userID string, fields model.Registration, hash string) error {
	return f(ctx, userID, fields, hash)
}

func TestRegisterPassesPasswordHashAndReturnsSavedID(t *testing.T) {
	fields := model.Registration{Login: "alice", Name: "Алиса", Surname: "Иванова", NotificationEmail: "alice@example.org"}
	const password = "test-password"
	var savedID string
	repo := repositoryFunc(func(ctx context.Context, id string, gotFields model.Registration, hash string) error {
		if ctx != t.Context() || id == "" || gotFields != fields {
			t.Fatal("unexpected account data")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
			t.Fatalf("repository must receive a valid bcrypt hash: %v", err)
		}
		savedID = id
		return nil
	})

	id, err := New(repo).Register(t.Context(), fields, password)
	if err != nil || id == "" || id != savedID {
		t.Fatalf("expected saved ID, got %q and %v", id, err)
	}
}

func TestRegisterPropagatesLoginConflict(t *testing.T) {
	repo := repositoryFunc(func(context.Context, string, model.Registration, string) error {
		return domainerrors.ErrLoginTaken
	})
	if id, err := New(repo).Register(t.Context(), model.Registration{Login: "alice"}, "test-password"); id != "" || !errors.Is(err, domainerrors.ErrLoginTaken) {
		t.Fatalf("expected conflict, got %q and %v", id, err)
	}
}

func TestCanceledRegistrationSkipsRepository(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).Register(ctx, model.Registration{}, "test-password"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want canceled context", err)
	}
}
