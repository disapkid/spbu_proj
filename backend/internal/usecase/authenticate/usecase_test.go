package authenticate

import (
	"context"
	"errors"
	"testing"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
)

func TestAuthenticateLooksUpTokenDigestAtCurrentTime(t *testing.T) {
	for _, lookupError := range []error{nil, domainerrors.ErrUnauthorized} {
		name := "active session"
		if lookupError != nil {
			name = "inactive session"
		}
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			startedAt := time.Now()
			wantUser := user.SessionUser{ID: "u1", Role: user.RoleTeacher}
			if lookupError != nil {
				wantUser = user.SessionUser{}
			}
			repo := testRepository(func(gotCtx context.Context, tokenHash string, now time.Time) (user.SessionUser, error) {
				if gotCtx != ctx || tokenHash != "3c469e9d6c5875d37a43f353d4f88e61fcf812c66eee3457465a40b0da4153e0" || now.Before(startedAt) || now.After(time.Now()) {
					t.Fatal("repository must receive the token digest and the current time")
				}
				return wantUser, lookupError
			})
			got, err := New(repo).Authenticate(ctx, "token")
			if got != wantUser || !errors.Is(err, lookupError) {
				t.Fatalf("got user %+v and error %v, want %+v and %v", got, err, wantUser, lookupError)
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
