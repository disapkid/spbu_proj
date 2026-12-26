package get_personal_data

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

func TestGetPersonalDataPassesAccessAndMapsProfile(t *testing.T) {
	handler := New(func(_ context.Context, access user.Access) (user.Profile, error) {
		if access != (user.Access{AuthenticatedID: "alice", RequestedID: "alice"}) {
			t.Fatalf("unexpected access: %+v", access)
		}
		return user.Profile{ID: "alice", Name: "Алиса", Surname: "Иванова", NotificationEmail: "alice@example.org"}, nil
	})

	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "alice"})
	res, err := handler.GetPersonalData(ctx, gen.GetPersonalDataParams{UserId: "alice"})
	result, ok := res.(*gen.FacultyProfile)
	if err != nil || !ok || result.ID != "alice" || result.Name != "Алиса Иванова" ||
		result.Initials != "АИ" || result.Email != "alice@example.org" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestGetPersonalDataReturnsUseCaseError(t *testing.T) {
	handler := New(func(context.Context, user.Access) (user.Profile, error) {
		return user.Profile{}, domainerrors.ErrProfileNotFound
	})
	res, err := handler.GetPersonalData(t.Context(), gen.GetPersonalDataParams{UserId: "alice"})
	if res != nil || !errors.Is(err, domainerrors.ErrProfileNotFound) {
		t.Fatalf("expected profile not found, got %v, %v", res, err)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).GetPersonalData(ctx, gen.GetPersonalDataParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
