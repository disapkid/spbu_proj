package register

import (
	"context"
	"errors"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/register"
)

func TestRegisterPassesNormalizedFieldsAndUnchangedPassword(t *testing.T) {
	want := usecase.Fields{Login: "Alice", Name: "Алиса", Surname: "Иванова", NotificationEmail: "alice@example.org"}
	const password = " Яяяя1! "
	handler := New(func(_ context.Context, fields usecase.Fields, gotPassword string) (string, error) {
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
		{"blank login", func(req *gen.RegisterRequest) { req.Login = " \t" }},
		{"blank name", func(req *gen.RegisterRequest) { req.Name = " " }},
		{"name with digit", func(req *gen.RegisterRequest) { req.Name = "A1" }},
		{"surname with other script", func(req *gen.RegisterRequest) { req.Surname = "李" }},
		{"email without domain suffix", func(req *gen.RegisterRequest) { req.Email = "user@domain" }},
		{"invalid email", func(req *gen.RegisterRequest) { req.Email = "not-an-email" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := gen.RegisterRequest{Login: "alice", Password: "Abcdef1!", Name: "Алиса", Surname: "Иванова", Email: "alice@example.org"}
			tc.makeBad(&req)
			if _, err := New(nil).Register(t.Context(), &req); !errors.Is(err, domainerrors.ErrInvalidRequest) {
				t.Fatalf("got error %v, want invalid request", err)
			}
		})
	}
}

func TestRegisterRequiresEachPasswordCategory(t *testing.T) {
	for _, password := range []string{"abcdef9!", "ABCDEF9!", "Abcdefg!", "Abcdef9 ", "Abcd1!🙂"} {
		req := &gen.RegisterRequest{Login: "user", Name: "Имя", Surname: "Иванов", Email: "test@example.org", Password: password}
		if _, err := New(nil).Register(t.Context(), req); !errors.Is(err, domainerrors.ErrInvalidPassword) {
			t.Fatalf("expected invalid password error, got %v", err)
		}
	}
}
