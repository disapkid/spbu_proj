package login

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func TestLoginPassesCredentialsAndReturnsSession(t *testing.T) {
	expiresAt := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	handler := New(func(_ context.Context, login, password string) (model.Session, error) {
		if login != "alice" || password != " password " {
			t.Fatal("login must be trimmed and the password must be passed unchanged")
		}
		return model.Session{UserID: "u1", Token: "token", ExpiresAt: expiresAt}, nil
	})

	res, err := handler.Login(t.Context(), &gen.LoginRequest{Login: " alice ", Password: " password "})
	result, ok := res.(*gen.LoginResponse)
	if err != nil || !ok || result.UserId != "u1" || result.Token != "token" || !result.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestLoginRejectsInvalidInput(t *testing.T) {
	handler := New(func(context.Context, string, string) (model.Session, error) {
		t.Fatal("invalid credentials reached the use case")
		return model.Session{}, nil
	})
	for _, req := range []gen.LoginRequest{
		{Login: " ", Password: "password"},
		{Login: "alice"},
		{Login: "alice", Password: strings.Repeat("x", 73)},
	} {
		if res, err := handler.Login(t.Context(), &req); res != nil || !errors.Is(err, domainerrors.ErrInvalidRequest) {
			t.Fatalf("expected invalid request, got %v, %v", res, err)
		}
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).Login(ctx, &gen.LoginRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
