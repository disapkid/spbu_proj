package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type testRepository struct {
	credentials func(context.Context, string) (string, string, error)
	save        func(context.Context, string, string, string, time.Time) error
	lookup      func(context.Context, string, time.Time) (string, error)
}

func (r testRepository) LoginCredentials(ctx context.Context, login string) (string, string, error) {
	return r.credentials(ctx, login)
}

func (r testRepository) SaveSession(ctx context.Context, userID, passwordHash, tokenHash string, expiresAt time.Time) error {
	return r.save(ctx, userID, passwordHash, tokenHash, expiresAt)
}

func (r testRepository) SessionUserID(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	return r.lookup(ctx, tokenHash, now)
}

func TestLoginStoresTokenDigestAndExpiry(t *testing.T) {
	ctx := t.Context()
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	var savedDigest string
	var savedExpiry time.Time
	repo := testRepository{
		credentials: func(gotCtx context.Context, login string) (string, string, error) {
			if login != "alice" || gotCtx != ctx {
				t.Fatalf("unexpected credential lookup for %q", login)
			}
			return "u1", string(hash), nil
		},
		save: func(gotCtx context.Context, userID, passwordHash, tokenHash string, expiry time.Time) error {
			if userID != "u1" || passwordHash != string(hash) || gotCtx != ctx {
				t.Fatal("session must be saved for the user and password hash verified during login")
			}
			savedDigest, savedExpiry = tokenHash, expiry
			return nil
		},
	}

	startedAt := time.Now().Truncate(time.Second)
	got, err := New(repo).Login(ctx, "alice", "test-password")
	if err != nil || got.UserID != "u1" || got.Token == "" {
		t.Fatalf("expected a session, got error %v", err)
	}
	const ttl = 7 * 24 * time.Hour
	if !savedExpiry.Equal(got.ExpiresAt) || savedExpiry.Before(startedAt.Add(ttl)) || savedExpiry.After(time.Now().Add(ttl)) {
		t.Fatalf("unexpected session expiry %v", savedExpiry)
	}
	if savedDigest != digest(got.Token) {
		t.Fatal("repository must receive the digest of the returned token")
	}
}

func TestLoginReturnsNoSessionOnFailure(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	writeError := errors.New("session write failed")
	for _, tc := range []struct {
		name, password, storedHash             string
		credentialsError, saveError, wantError error
	}{
		{name: "unknown login", password: "test-password", credentialsError: domainerrors.ErrInvalidCredentials, wantError: domainerrors.ErrInvalidCredentials},
		{name: "wrong password", password: "wrong", wantError: domainerrors.ErrInvalidCredentials},
		{name: "corrupt password hash", password: "test-password", storedHash: "invalid", wantError: bcrypt.ErrHashTooShort},
		{name: "session write failed", password: "test-password", saveError: writeError, wantError: writeError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := testRepository{
				credentials: func(context.Context, string) (string, string, error) {
					if tc.storedHash != "" {
						return "u1", tc.storedHash, nil
					}
					return "u1", string(hash), tc.credentialsError
				},
				save: func(context.Context, string, string, string, time.Time) error {
					if tc.saveError == nil {
						t.Fatal("session write attempted without valid credentials")
					}
					return tc.saveError
				},
			}
			got, err := New(repo).Login(t.Context(), "alice", tc.password)
			if got != (model.Session{}) || !errors.Is(err, tc.wantError) {
				t.Fatalf("expected no session and error %v, got %v", tc.wantError, err)
			}
		})
	}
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
			repo := testRepository{lookup: func(gotCtx context.Context, tokenHash string, now time.Time) (string, error) {
				if gotCtx != ctx || tokenHash != digest("token") || now.Before(startedAt) || now.After(time.Now()) {
					t.Fatal("repository must receive the token digest and the current time")
				}
				return wantUser, lookupError
			}}
			got, err := New(repo).Authenticate(ctx, "token")
			if got != wantUser || !errors.Is(err, lookupError) {
				t.Fatalf("got user %q and error %v, want %q and %v", got, err, wantUser, lookupError)
			}
		})
	}
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func TestCanceledSessionOperationsSkipRepository(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	uc := New(nil)
	if _, err := uc.Login(ctx, "alice", "password"); !errors.Is(err, context.Canceled) {
		t.Fatalf("login: expected canceled context, got %v", err)
	}
	if _, err := uc.Authenticate(ctx, "token"); !errors.Is(err, context.Canceled) {
		t.Fatalf("authenticate: expected canceled context, got %v", err)
	}
}

func TestLoginStopsAfterCredentialLookupIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := testRepository{credentials: func(context.Context, string) (string, string, error) {
		cancel()
		return "alice", "invalid hash", nil
	}}
	if _, err := New(repo).Login(ctx, "alice", "password"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before password verification, got %v", err)
	}
}
