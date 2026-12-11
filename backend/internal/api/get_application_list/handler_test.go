package get_application_list

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func TestGetApplicationListPassesRoleFilterAndAccess(t *testing.T) {
	handler := New(func(_ context.Context, access model.UserAccess, role model.Role, status model.Status) ([]model.Application, error) {
		if access != (model.UserAccess{AuthenticatedID: "admin", RequestedID: ""}) ||
			role != model.RoleAdmin || status != model.OnWork {
			t.Fatalf("unexpected arguments: %+v, %q, %q", access, role, status)
		}
		return []model.Application{{ID: 42, Status: model.OnWork}}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), "admin")
	res, err := handler.GetApplicationList(ctx, gen.GetApplicationListParams{
		XUserRole: gen.UserRoleAdmin,
		Filter:    "on_work",
	})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || len(*result) != 1 || (*result)[0].ID != 42 || (*result)[0].Status != "on_work" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestGetApplicationListReturnsAnEmptyArray(t *testing.T) {
	handler := New(func(_ context.Context, access model.UserAccess, role model.Role, status model.Status) ([]model.Application, error) {
		if access.RequestedID != "alice" || role != model.RoleTeacher || status != "" {
			t.Fatalf("expected teacher role with alice and empty filter, got %+v, %q, %q", access, role, status)
		}
		return nil, nil
	})
	res, err := handler.GetApplicationList(t.Context(), gen.GetApplicationListParams{
		UserId:    gen.NewOptString("alice"),
		XUserRole: gen.UserRoleTeacher,
	})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || *result == nil || len(*result) != 0 {
		t.Fatalf("expected an empty array, got %v, %v", res, err)
	}
}

func TestGetApplicationListRejectsInvalidRoleOrMissingTeacherUserId(t *testing.T) {
	handler := New(func(context.Context, model.UserAccess, model.Role, model.Status) ([]model.Application, error) {
		t.Fatal("invalid request reached the use case")
		return nil, nil
	})
	for _, params := range []gen.GetApplicationListParams{
		{UserId: gen.NewOptString("alice"), XUserRole: "unknown"},
		{XUserRole: gen.UserRoleTeacher},
		{UserId: gen.NewOptString(" "), XUserRole: gen.UserRoleTeacher},
	} {
		res, err := handler.GetApplicationList(t.Context(), params)
		if res != nil || !errors.Is(err, domainerrors.ErrInvalidParams) {
			t.Fatalf("expected invalid params error for %+v, got %v, %v", params, res, err)
		}
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).GetApplicationList(ctx, gen.GetApplicationListParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
