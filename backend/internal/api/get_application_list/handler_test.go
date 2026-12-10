package get_application_list

import (
	"context"
	"errors"
	"testing"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func TestGetApplicationListPassesFilterAndAccess(t *testing.T) {
	handler := New(func(_ context.Context, access model.UserAccess, status model.Status) ([]model.Application, error) {
		if access != (model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}) || status != model.OnWork {
			t.Fatalf("unexpected arguments: %+v, %q", access, status)
		}
		return []model.Application{{ID: 42, Status: model.OnWork}}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), "alice")
	res, err := handler.GetApplicationList(ctx, gen.GetApplicationListParams{UserId: "alice", Filter: "on_work"})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || len(*result) != 1 || (*result)[0].ID != 42 || (*result)[0].Status != "on_work" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestGetApplicationListReturnsAnEmptyArray(t *testing.T) {
	handler := New(func(_ context.Context, _ model.UserAccess, status model.Status) ([]model.Application, error) {
		if status != "" {
			t.Fatalf("expected empty filter, got %q", status)
		}
		return nil, nil
	})
	res, err := handler.GetApplicationList(t.Context(), gen.GetApplicationListParams{UserId: "alice"})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || *result == nil || len(*result) != 0 {
		t.Fatalf("expected an empty array, got %v, %v", res, err)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(nil).GetApplicationList(ctx, gen.GetApplicationListParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
