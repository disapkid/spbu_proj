package register

import (
	"context"
	"errors"
	"strings"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func TestRegisterPassesNormalizedFieldsAndUnchangedPassword(t *testing.T) {
	want := model.Registration{Login: "Alice", Name: "Алиса", Surname: "Иванова", NotificationEmail: "alice@example.org"}
	const password = " password "
	handler := New(func(_ context.Context, fields model.Registration, gotPassword string) (string, error) {
		if fields != want || gotPassword != password {
			t.Fatal("unexpected registration input")
		}
		return "user-1", nil
	})
	result, err := handler.Register(t.Context(), &gen.RegisterRequest{
		Login: " Alice ", Password: password, Name: " Алиса ", Surname: " Иванова ", Email: "alice@example.org",
	})
	response, ok := result.(*gen.RegisterResponse)
	if err != nil || !ok || response.UserId != "user-1" {
		t.Fatalf("unexpected response: %v, %v", result, err)
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		makeBad func(*gen.RegisterRequest)
	}{
		{"short password", func(req *gen.RegisterRequest) { req.Password = "short" }},
		{"password over 72 bytes", func(req *gen.RegisterRequest) { req.Password = strings.Repeat("я", 37) }},
		{"blank name", func(req *gen.RegisterRequest) { req.Name = " " }},
		{"invalid email", func(req *gen.RegisterRequest) { req.Email = "not-an-email" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := gen.RegisterRequest{Login: "alice", Password: "password", Name: "Алиса", Surname: "Иванова", Email: "alice@example.org"}
			tc.makeBad(&req)
			if _, err := New(nil).Register(t.Context(), &req); !errors.Is(err, domainerrors.ErrInvalidRequest) {
				t.Fatalf("got error %v, want invalid request", err)
			}
		})
	}
}
