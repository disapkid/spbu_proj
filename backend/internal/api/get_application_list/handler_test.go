package get_application_list_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"spbu_proj/internal/api/get_application_list"
	"spbu_proj/internal/api/internal/apitest"
	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

func TestGetApplicationListPassesRoleFilterAndAccess(t *testing.T) {
	handler := get_application_list.New(func(_ context.Context, session user.SessionUser, requestedID string, status application.Status) ([]application.Application, error) {
		if session != (user.SessionUser{ID: "admin", Role: user.RoleAdmin}) || requestedID != "" || status != application.OnWork {
			t.Fatalf("unexpected arguments: %+v, %q, %q", session, requestedID, status)
		}
		return []application.Application{{ID: 42, Status: application.OnWork}}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "admin", Role: user.RoleAdmin})
	res, err := handler.GetApplicationList(ctx, gen.GetApplicationListParams{
		Filter: "on_work",
	})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || len(*result) != 1 || (*result)[0].ID != 42 || (*result)[0].Status != "on_work" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestGetApplicationListReturnsAnEmptyArray(t *testing.T) {
	handler := get_application_list.New(func(_ context.Context, session user.SessionUser, requestedID string, status application.Status) ([]application.Application, error) {
		if requestedID != "alice" || session.ID != "alice" || status != "" {
			t.Fatalf("expected teacher role with alice and empty filter, got %+v, %q, %q", session, requestedID, status)
		}
		return nil, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "alice", Role: user.RoleTeacher})
	res, err := handler.GetApplicationList(ctx, gen.GetApplicationListParams{
		UserId: gen.NewOptString("alice"),
	})
	result, ok := res.(*gen.GetApplicationListOKApplicationJSON)
	if err != nil || !ok || *result == nil || len(*result) != 0 {
		t.Fatalf("expected an empty array, got %v, %v", res, err)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := get_application_list.New(nil).GetApplicationList(ctx, gen.GetApplicationListParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestApplicationListBySession(t *testing.T) {
	server, db, _ := apitest.NewServer(t, "../../../migrations")

	contentType, body := apitest.ApplicationForm(t)
	aliceApp := apitest.Decode[gen.Application](t, apitest.Send(t, server, "PUT", "/api/v1/applications?userId=alice", "alice-token", contentType, body, http.StatusOK))
	contentType, body = apitest.ApplicationForm(t)
	bobApp := apitest.Decode[gen.Application](t, apitest.Send(t, server, "PUT", "/api/v1/applications?userId=bob", "bob-token", contentType, body, http.StatusOK))
	// A previously submitted application remains visible after the author becomes an admin.
	var adminAppID int64
	if err := db.QueryRow(`INSERT INTO applications (user_id, title, description) VALUES ('admin', 'Previous', 'Summary') RETURNING id`).Scan(&adminAppID); err != nil {
		t.Fatal(err)
	}

	apitest.Send(t, server, "PATCH", fmt.Sprintf("/api/v1/admin/applications/%d/status", bobApp.ID),
		"admin-token", "application/json", strings.NewReader(`{"status":"on_work"}`), http.StatusOK)

	assertList := func(token, roleHeader, filter string, want ...gen.ApplicationNumber) {
		t.Helper()
		res := apitest.SendWithRole(t, server, "GET", "/api/v1/applications?filter="+filter, token, roleHeader, "", nil, http.StatusOK)
		list := apitest.Decode[[]gen.Application](t, res)
		if len(list) != len(want) {
			t.Fatalf("got %d applications, want %v", len(list), want)
		}
		for i, id := range want {
			if list[i].ID != id {
				t.Fatalf("application %d: got %d, want %d", i, list[i].ID, id)
			}
		}
		if filter == "on_work" && len(list) > 0 && list[0].Department != "Кафедра 2" {
			t.Fatalf("unexpected department: %q", list[0].Department)
		}
	}
	all := []gen.ApplicationNumber{gen.ApplicationNumber(adminAppID), bobApp.ID, aliceApp.ID}
	assertList("admin-token", "", "", all...)
	assertList("admin-token", "", "on_work", bobApp.ID)
	assertList("alice-token", "", "", aliceApp.ID)
	assertList("alice-token", "", "on_work")
	assertList("alice-token", "admin", "", aliceApp.ID)
	assertList("admin-token", "teacher", "", all...)
	apitest.Send(t, server, "GET", "/api/v1/applications?userId=alice&filter=", "admin-token", "", nil, http.StatusForbidden)
	apitest.ExecSQL(t, db, "UPDATE user_data SET role = ? WHERE user_id = ?", "teacher", "admin")
	assertList("admin-token", "", "", gen.ApplicationNumber(adminAppID))
}
