package api_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"spbu_proj/internal/api/internal/apitest"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/generated"
)

func TestApplicationWorkflow(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../migrations")
	const listPath = "/api/v1/applications?userId=alice&filter="
	const profilePath = "/api/v1/personal-data?userId=alice"

	profile := apitest.Decode[generated.FacultyProfile](t, apitest.Send(t, server, "GET", profilePath, "alice-token", "", nil, 200))
	if profile.ID != "alice" || profile.Name != "Алиса Иванова" || profile.Initials != "АИ" || profile.Department != "Кафедра 1" ||
		profile.Email != "alice@example.org" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if response := apitest.Send(t, server, "GET", listPath, "alice-token", "", nil, 200); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("expected empty array, got %s", response.Body)
	}

	pdf := "%PDF-1.7\n"
	png := "\x89PNG\r\n\x1a\n"
	const payload = `{"revision":"","title":"Учебная работа","achievements":[{"categoryCode":"1005","description":"Пример","links":[],"documentIds":[],"fileCount":2}]}`
	draft := apitest.Decode[generated.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", payload, 200,
		apitest.Evidence{Name: "report.pdf", Body: pdf}, apitest.Evidence{Name: "scan.png", Body: png}))
	created := apitest.Decode[generated.Application](t, apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 200))
	if created.ID < 1 || len(created.Achievements) != 1 ||
		created.Department != "Кафедра 1" || created.Status != "submitted" ||
		len(created.Story) != 3 || !created.Story[0].Done || created.Story[1].Done || !created.Story[1].Date.IsNull() {
		t.Fatalf("unexpected application: %+v", created)
	}
	docs := created.Achievements[0].Documents
	if len(docs) != 2 || docs[0].Name != "report.pdf" || docs[0].Size != int64(len(pdf)) || docs[1].Size != int64(len(png)) {
		t.Fatalf("unexpected documents: %+v", docs)
	}
	checkObject(t, db, objects, "report.pdf", pdf, "application/pdf")
	checkObject(t, db, objects, "scan.png", png, "image/png")
	if response := apitest.Send(t, server, "GET", "/api/v1/applications?userId=bob&filter=", "bob-token", "", nil, 200); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("another user saw the application: %s", response.Body)
	}

	apitest.ExecSQL(t, db, "UPDATE user_data SET department = 'Кафедра 2' WHERE user_id = 'alice'")
	apitest.ExecSQL(t, db, "UPDATE applications SET status = 'on_work' WHERE id = ?", created.ID)
	second := apitest.SubmitWithLink(t, server, "alice-token")
	if second.ID <= created.ID || second.Status != "submitted" || len(second.Achievements) != 1 || second.Achievements[0].Documents == nil || len(second.Achievements[0].Documents) != 0 {
		t.Fatalf("unexpected application without documents: %+v", second)
	}
	all := apitest.Decode[[]generated.Application](t, apitest.Send(t, server, "GET", listPath, "alice-token", "", nil, 200))
	if len(all) != 2 || all[0].ID != second.ID || all[1].ID != created.ID || len(all[1].Achievements[0].Documents) != 2 {
		t.Fatalf("unexpected list: %+v", all)
	}
	filtered := apitest.Decode[[]generated.Application](t, apitest.Send(t, server, "GET", listPath+"on_work", "alice-token", "", nil, 200))
	if len(filtered) != 1 || filtered[0].ID != created.ID || filtered[0].Department != "Кафедра 2" ||
		!filtered[0].Story[1].Done || filtered[0].Story[2].Done {
		t.Fatalf("unexpected status filter result: %+v", filtered)
	}
}

func TestLoginIssuesAndReplacesTemporaryToken(t *testing.T) {
	server, db, _ := apitest.NewServer(t, "../../migrations")
	const loginPath = "/api/v1/auth/login"
	const profilePath = "/api/v1/personal-data?userId=alice"
	apitest.Send(t, server, "POST", loginPath, "", "application/json", strings.NewReader(`{"login":"alice","password":"wrong"}`), 401)
	apitest.Send(t, server, "POST", loginPath, "", "application/json", strings.NewReader(`{"login":" ","password":"test-password"}`), 400)
	login := func() generated.LoginResponse {
		t.Helper()
		response := apitest.Send(t, server, "POST", loginPath, "", "application/json",
			strings.NewReader(`{"login":"alice","password":"test-password"}`), 200)
		if response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("login response must not be cached")
		}
		return apitest.Decode[generated.LoginResponse](t, response)
	}
	first := login()
	const sessionTTL = 7 * 24 * time.Hour
	remaining := time.Until(first.ExpiresAt)
	if first.UserId != "alice" || first.Token == "" || remaining < sessionTTL-time.Minute || remaining > sessionTTL {
		t.Fatal("unexpected session metadata")
	}
	var storedHash string
	if err := db.QueryRow("SELECT auth_token_hash FROM users WHERE id = 'alice'").Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if storedHash != apitest.TokenDigest(first.Token) {
		t.Fatal("database must store only a digest of the session token")
	}

	apitest.Send(t, server, "GET", profilePath, first.Token, "", nil, 200)
	apitest.Send(t, server, "GET", "/api/v1/personal-data?userId=bob", first.Token, "", nil, 403)
	apitest.Send(t, server, "GET", "/api/v1/personal-data", first.Token, "", nil, 400)
	second := login()
	apitest.Send(t, server, "GET", profilePath, first.Token, "", nil, 401)
	apitest.Send(t, server, "GET", profilePath, second.Token, "", nil, 200)
	apitest.ExecSQL(t, db, "UPDATE users SET auth_token_expires_at = ? WHERE id = 'alice'", time.Now().Add(-time.Second).Unix())
	apitest.Send(t, server, "GET", profilePath, second.Token, "", nil, 401)
}

func TestValidationAndAuthorization(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../migrations")
	for _, tc := range []struct {
		method, path, token, body string
		want                      int
	}{
		{"GET", "/applications?userId=alice&filter=", "", "", 401},
		{"GET", "/personal-data?userId=alice", "unknown", "", 401},
		{"GET", "/personal-data?userId=bob", "alice-token", "", 403},
		{"GET", "/applications?userId=bob&filter=", "alice-token", "", 403},
		{"GET", "/applications?filter=", "missing-token", "", 200},
		{"GET", "/applications?userId=alice&filter=", "alice-token", "", 200},
		{"GET", "/personal-data?userId=missing", "missing-token", "", 404},
		{"GET", "/applications?userId=alice", "alice-token", "", 404},
		{"GET", "/applications", "admin-token", "", 404},
		{"GET", "/applications?userId=alice&filter=wrong", "alice-token", "", 400},
		{"GET", "/applications?userId=%20&filter=", "admin-token", "", 400},
		{"GET", "/personal-data?userId=%20", "alice-token", "", 400},
	} {
		t.Run(tc.method+" "+tc.path+tc.body, func(t *testing.T) {
			response := apitest.Send(t, server, tc.method, "/api/v1"+tc.path, tc.token, "application/json", strings.NewReader(tc.body), tc.want)
			if tc.want == 401 && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("missing Bearer challenge: %v", response.Header())
			}
		})
	}
	const payload = `{"revision":"","achievements":[{"categoryCode":"1005","description":"","links":[],"documentIds":[],"fileCount":1}]}`
	apitest.PutDraft(t, server, "alice-token", payload, 400, apitest.Evidence{Name: "test.pdf", Body: strings.Repeat("x", application.MaxDocumentSize+1)})
	if len(objects) != 0 {
		t.Fatal("oversized document left objects in storage")
	}
}

func TestRemovedApplicationEndpoints(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../migrations")
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"PUT", "/applications?userId=alice", 405},
		{"PATCH", "/applications/1?userId=alice", 405},
		{"GET", "/applications/1/documents/1", 404},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, nil)
		req.Header.Set("Authorization", "Bearer alice-token")
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, res.Code, tc.want)
		}
	}
}

func TestSaveDraftRollsBackWhenDocumentMetadataCannotBeSaved(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../migrations")
	apitest.ExecSQL(t, db, `CREATE TRIGGER reject_document BEFORE INSERT ON achievement_documents
		BEGIN SELECT RAISE(ABORT, 'test write failure'); END`)
	const payload = `{"revision":"","achievements":[{"categoryCode":"1005","description":"","links":[],"documentIds":[],"fileCount":1}]}`
	response := apitest.PutDraft(t, server, "alice-token", payload, 500, apitest.Evidence{Name: "file.pdf", Body: "%PDF-1.7"})
	if got := apitest.Decode[generated.Error](t, response).Message; got != "Внутренняя ошибка сервера" {
		t.Fatalf("unexpected internal error response: %q", got)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM applications").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 || len(objects) != 0 {
		t.Fatalf("incomplete write: %d applications, %d objects", count, len(objects))
	}
}

func checkObject(t *testing.T, db *sql.DB, objects apitest.Objects, filename, content, contentType string) {
	t.Helper()
	var key, storedType string
	if err := db.QueryRow("SELECT object_key, content_type FROM achievement_documents WHERE original_name = ?", filename).Scan(&key, &storedType); err != nil {
		t.Fatal(err)
	}
	if storedType != contentType {
		t.Fatalf("stored document type for %s: got %q, want %q", filename, storedType, contentType)
	}
	if object := objects[key]; object.Content != content || object.ContentType != contentType {
		t.Fatalf("unexpected object for %s: %+v", filename, object)
	}
}

func TestInterruptedRequestStopsBeforeBodyDecoding(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../migrations")
	for _, name := range []string{"canceled", "expired deadline"} {
		t.Run(name, func(t *testing.T) {
			var ctx context.Context
			var cancel context.CancelFunc
			if name == "canceled" {
				ctx, cancel = context.WithCancel(t.Context())
				cancel()
			} else {
				ctx, cancel = context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
				defer cancel()
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/auth/login", unreadableBody{t})
			req.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			server.ServeHTTP(response, req)
			if response.Code != http.StatusInternalServerError {
				t.Fatalf("unexpected status for interrupted request: %d", response.Code)
			}
		})
	}
}

func TestRegisterAndCheckLogin(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../migrations")
	const checkPath = "/api/v1/auth/check-login?login=new-user"
	const registerPath = "/api/v1/auth/register"
	password := strings.Repeat("я", 40) + "А1!"
	body := `{"login":" new-user ","password":"` + password + `","name":"Анна","surname":"Смирнова","email":"anna@example.org"}`
	response := apitest.Send(t, server, "GET", checkPath, "", "", nil, http.StatusNoContent)
	if response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected an empty, non-cacheable availability response")
	}
	apitest.Send(t, server, "GET", "/api/v1/auth/check-login", "", "", nil, http.StatusBadRequest)
	apitest.Send(t, server, "GET", "/api/v1/auth/check-login?login=alice", "", "", nil, http.StatusConflict)
	registered := apitest.Decode[generated.RegisterResponse](t,
		apitest.Send(t, server, "POST", registerPath, "", "application/json", strings.NewReader(body), http.StatusCreated))
	if registered.UserId == "" {
		t.Fatal("missing registered user ID")
	}
	apitest.Send(t, server, "GET", checkPath, "", "", nil, http.StatusConflict)
	apitest.Send(t, server, "POST", registerPath, "", "application/json", strings.NewReader(body), http.StatusConflict)

	apitest.Send(t, server, "POST", "/api/v1/auth/login", "", "application/json",
		strings.NewReader(`{"login":"new-user","password":"`+password+`x"}`), http.StatusUnauthorized)
	session := apitest.Decode[generated.LoginResponse](t,
		apitest.Send(t, server, "POST", "/api/v1/auth/login", "", "application/json",
			strings.NewReader(`{"login":"new-user","password":"`+password+`"}`), http.StatusOK))
	if session.UserId != registered.UserId || session.Token == "" {
		t.Fatal("expected registered user to be able to log in")
	}
	profile := apitest.Decode[generated.FacultyProfile](t,
		apitest.Send(t, server, "GET", "/api/v1/personal-data?userId="+session.UserId, session.Token, "", nil, http.StatusOK))
	if profile.Name != "Анна Смирнова" || profile.Email != "anna@example.org" || profile.Role != "" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
}

func TestRegistrationRollsBackWhenProfileCannotBeSaved(t *testing.T) {
	server, db, _ := apitest.NewServer(t, "../../migrations")
	apitest.ExecSQL(t, db, `CREATE TRIGGER reject_profile BEFORE INSERT ON user_data
		BEGIN SELECT RAISE(ABORT, 'test profile write failure'); END`)
	apitest.Send(t, server, "POST", "/api/v1/auth/register", "", "application/json",
		strings.NewReader(`{"login":"rollback-user","password":"Abcdef1!","name":"Анна","surname":"Смирнова","email":"anna@example.org"}`),
		http.StatusInternalServerError)
	apitest.Send(t, server, "GET", "/api/v1/auth/check-login?login=rollback-user", "", "", nil, http.StatusNoContent)
}

func TestAdminApplicationStatusWorkflow(t *testing.T) {
	server, db, _ := apitest.NewServer(t, "../../migrations")
	draft := apitest.DraftWithDocument(t, server)
	first := apitest.Decode[generated.Application](t, apitest.SubmitDraft(t, server, "alice-token", draft.Revision, 200))
	second := apitest.SubmitWithLink(t, server, "alice-token")

	firstPath := fmt.Sprintf("/api/v1/admin/applications/%d/status", first.ID)
	secondPath := fmt.Sprintf("/api/v1/admin/applications/%d/status", second.ID)

	// submitted -> on_work
	onWork := apitest.Decode[generated.Application](t, apitest.Send(t, server, "PATCH", firstPath, "admin-token",
		"application/json", strings.NewReader(`{"status":"on_work"}`), http.StatusOK))
	if onWork.ID != first.ID || onWork.Status != generated.ApplicationStatusOnWork ||
		onWork.Department != "Кафедра 1" || len(onWork.Achievements[0].Documents) != 1 ||
		!onWork.Story[1].Done || onWork.Story[2].Done {
		t.Fatalf("unexpected on_work response: %+v", onWork)
	}
	var reviewerID string
	if err := db.QueryRow("SELECT reviewer_id FROM applications WHERE id = ?", first.ID).Scan(&reviewerID); err != nil {
		t.Fatal(err)
	}
	if reviewerID != "admin" {
		t.Fatalf("got reviewer_id %q, want admin", reviewerID)
	}

	// Reject backward and same-status transitions from on_work.
	apitest.Send(t, server, "PATCH", firstPath, "admin-token", "application/json", strings.NewReader(`{"status":"submitted"}`), http.StatusConflict)
	apitest.Send(t, server, "PATCH", firstPath, "admin-token", "application/json", strings.NewReader(`{"status":"on_work"}`), http.StatusConflict)

	// on_work -> approved
	approved := apitest.Decode[generated.Application](t, apitest.Send(t, server, "PATCH", firstPath, "admin-token",
		"application/json", strings.NewReader(`{"status":"approved"}`), http.StatusOK))
	if approved.Status != generated.ApplicationStatusApproved || !approved.Story[2].Done || approved.Story[2].Label != "Одобрено" {
		t.Fatalf("unexpected approved response: %+v", approved)
	}

	// Terminal approved cannot move anywhere.
	for _, next := range []string{"submitted", "on_work", "approved", "rejected"} {
		apitest.Send(t, server, "PATCH", firstPath, "admin-token", "application/json",
			strings.NewReader(fmt.Sprintf(`{"status":%q}`, next)), http.StatusConflict)
	}

	// submitted -> rejected directly
	rejected := apitest.Decode[generated.Application](t, apitest.Send(t, server, "PATCH", secondPath, "admin-token",
		"application/json", strings.NewReader(`{"status":"rejected"}`), http.StatusOK))
	if rejected.Status != generated.ApplicationStatusRejected || !rejected.Story[1].Done ||
		!rejected.Story[2].Done || rejected.Story[2].Label != "Отклонено" {
		t.Fatalf("unexpected rejected response: %+v", rejected)
	}

	// Terminal rejected cannot move anywhere.
	for _, next := range []string{"submitted", "on_work", "approved", "rejected"} {
		apitest.Send(t, server, "PATCH", secondPath, "admin-token", "application/json",
			strings.NewReader(fmt.Sprintf(`{"status":%q}`, next)), http.StatusConflict)
	}

	// Filter GET /applications by rejected returns only the rejected application.
	list := apitest.Decode[[]generated.Application](t, apitest.Send(t, server, "GET", "/api/v1/applications?userId=alice&filter=rejected", "alice-token", "", nil, http.StatusOK))
	if len(list) != 1 || list[0].ID != second.ID || list[0].Status != generated.ApplicationStatusRejected {
		t.Fatalf("unexpected rejected filter list: %+v", list)
	}
}

func TestAdminApplicationStatusAuthorizationAndValidation(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../migrations")
	created := apitest.SubmitWithLink(t, server, "alice-token")
	path := fmt.Sprintf("/admin/applications/%d/status", created.ID)

	for _, tc := range []struct {
		name, path, token, body string
		want                    int
	}{
		{"missing token", path, "", `{"status":"on_work"}`, http.StatusUnauthorized},
		{"unknown token", path, "unknown", `{"status":"on_work"}`, http.StatusUnauthorized},
		{"non-admin user", path, "alice-token", `{"status":"on_work"}`, http.StatusForbidden},
		{"user without profile", path, "missing-token", `{"status":"on_work"}`, http.StatusForbidden},
		{"missing application", "/admin/applications/999/status", "admin-token", `{"status":"on_work"}`, http.StatusNotFound},
		{"invalid application number", "/admin/applications/0/status", "admin-token", `{"status":"on_work"}`, http.StatusBadRequest},
		{"invalid status", path, "admin-token", `{"status":"unknown"}`, http.StatusBadRequest},
		{"empty body", path, "admin-token", `{}`, http.StatusBadRequest},
		{"extra field", path, "admin-token", `{"status":"on_work","extra":true}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := apitest.Send(t, server, "PATCH", "/api/v1"+tc.path, tc.token, "application/json", strings.NewReader(tc.body), tc.want)
			if tc.want == http.StatusUnauthorized && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("missing Bearer challenge: %v", response.Header())
			}
		})
	}
}
