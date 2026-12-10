package check_login

import (
	"context"
	"errors"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
)

type repositoryFunc func(context.Context, string) (bool, error)

func (f repositoryFunc) LoginExists(ctx context.Context, login string) (bool, error) {
	return f(ctx, login)
}

func TestCheckLogin(t *testing.T) {
	dbError := errors.New("lookup failed")
	for _, tc := range []struct {
		name             string
		exists           bool
		repoErr, wantErr error
	}{
		{name: "available"},
		{name: "taken", exists: true, wantErr: domainerrors.ErrLoginTaken},
		{name: "repository error", repoErr: dbError, wantErr: dbError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uc := New(repositoryFunc(func(ctx context.Context, login string) (bool, error) {
				if ctx != t.Context() || login != "alice" {
					t.Fatal("unexpected login lookup")
				}
				return tc.exists, tc.repoErr
			}))
			if err := uc.CheckLogin(t.Context(), "alice"); !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := New(nil).CheckLogin(ctx, "alice"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want canceled context", err)
	}
}
