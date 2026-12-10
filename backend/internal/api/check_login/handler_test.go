package check_login

import (
	"context"
	"errors"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	gen "spbu_proj/internal/generated"
)

func TestCheckLoginNormalizesAndDelegates(t *testing.T) {
	for _, want := range []error{nil, domainerrors.ErrLoginTaken} {
		handler := New(func(_ context.Context, login string) error {
			if login != "Alice" {
				t.Fatalf("got login %q, want Alice", login)
			}
			return want
		})
		result, err := handler.CheckLogin(t.Context(), gen.CheckLoginParams{Login: " Alice "})
		if !errors.Is(err, want) {
			t.Fatalf("got error %v, want %v", err, want)
		}
		if want == nil {
			if _, ok := result.(*gen.CheckLoginNoContent); !ok {
				t.Fatalf("unexpected response %T", result)
			}
		}
	}
}

func TestCheckLoginRejectsBlankLogin(t *testing.T) {
	if _, err := New(nil).CheckLogin(t.Context(), gen.CheckLoginParams{Login: " "}); !errors.Is(err, domainerrors.ErrInvalidRequest) {
		t.Fatalf("got error %v, want invalid request", err)
	}
}
