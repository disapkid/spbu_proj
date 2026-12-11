package authenticate

import (
	"context"
	"errors"
	"testing"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
)

type testRepository func(context.Context, string, time.Time) (string, error)

func (lookup testRepository) SessionUserID(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	return lookup(ctx, tokenHash, now)
}

func TestAuthenticateLooksUpTokenDigestAtCurrentTime(t *testing.T) {
	for _, lookupError := range []error{nil, domainerrors.ErrUnauthorized} {
		name := "active session"
		if lookupError != nil {
			name = "inactive session"
		}
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			startedAt := time.Now()
			wantUser := "u1"
			if lookupError != nil {
				wantUser = ""
			}
			repo := testRepository(func(gotCtx context.Context, tokenHash string, now time.Time) (string, error) {
				if gotCtx != ctx || tokenHash != "3c469e9d6c5875d37a43f353d4f88e61fcf812c66eee3457465a40b0da4153e0" || now.Before(startedAt) || now.After(time.Now()) {
					t.Fatal("repository must receive the token digest and the current time")
				}
				return wantUser, lookupError
			})
			got, err := New(repo).Authenticate(ctx, "token")
			if got != wantUser || !errors.Is(err, lookupError) {
				t.Fatalf("got user %q and error %v, want %q and %v", got, err, wantUser, lookupError)
			}
		})
	}
}

func TestCanceledAuthenticateSkipsRepository(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).Authenticate(ctx, "token"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
