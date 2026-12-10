package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"spbu_proj/internal/api"
	"spbu_proj/internal/domain/model"
	"spbu_proj/internal/generated"
	"spbu_proj/internal/repository"
	checklogin "spbu_proj/internal/usecase/check_login"
	listapplications "spbu_proj/internal/usecase/get_application_list_required"
	getprofile "spbu_proj/internal/usecase/get_personal_data_request"
	patchapplication "spbu_proj/internal/usecase/patch_application_request"
	putapplication "spbu_proj/internal/usecase/put_application_request"
	"spbu_proj/internal/usecase/register"
	"spbu_proj/internal/usecase/session"
)

func TestApplicationWorkflow(t *testing.T) {
	server, db, objects := testServer(t)
	const listPath = "/api/v1/applications?userId=alice&filter="
	const putPath = "/api/v1/applications?userId=alice"
	const profilePath = "/api/v1/personal-data?userId=alice"

	profile := decode[generated.FacultyProfile](t, send(t, server, "GET", profilePath, "alice-token", "", nil, 200))
	if profile.ID != "alice" || profile.Name != "Алиса Иванова" || profile.Initials != "АИ" || profile.Department != "Кафедра 1" ||
		profile.Email != "alice@example.org" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if response := send(t, server, "GET", listPath, "alice-token", "", nil, 200); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("expected empty array, got %s", response.Body)
	}

	pdf := "%PDF-1.7\n"
	png := "\x89PNG\r\n\x1a\n"
	contentType, body := form(t, pdf, png)
	created := decode[generated.Application](t, send(t, server, "PUT", putPath, "alice-token", contentType, body, 200))
	if created.ID < 1 || created.Title != "Заявка" ||
		created.Department != "Кафедра 1" || created.Status != "submitted" ||
		len(created.Story) != 3 || !created.Story[0].Done || created.Story[1].Done || !created.Story[1].Date.IsNull() {
		t.Fatalf("unexpected application: %+v", created)
	}
	if len(created.Documents) != 2 || created.Documents[0].Name != "doc-0" ||
		created.Documents[0].Size != int64(len(pdf)) || created.Documents[1].Size != int64(len(png)) {
		t.Fatalf("unexpected documents: %+v", created.Documents)
	}
	checkObject(t, db, objects, "doc-0", pdf, "application/pdf")
	checkObject(t, db, objects, "doc-1", png, "image/png")

	patchPath := fmt.Sprintf("/api/v1/applications/%d?userId=alice", created.ID)
	updated := decode[generated.Application](t, send(t, server, "PATCH", patchPath, "alice-token",
		"application/json", strings.NewReader(`{"summary":"Уточнение"}`), 200))
	if updated.Summary != "Уточнение" || updated.Title != created.Title ||
		updated.Status != created.Status || !updated.Date.Equal(created.Date) || len(updated.Documents) != 2 {
		t.Fatalf("PATCH changed unrelated fields: %+v", updated)
	}

	forbidden := send(t, server, "PATCH", patchPath, "bob-token", "application/json",
		strings.NewReader(`{"summary":"Чужое изменение"}`), 403)
	if got := decode[generated.Error](t, forbidden).Message; got != "Нет доступа к данным указанного пользователя" {
		t.Fatalf("unexpected forbidden response: %q", got)
	}
	missing := send(t, server, "PATCH", strings.Replace(patchPath, "alice", "bob", 1), "bob-token", "application/json",
		strings.NewReader(`{"summary":"Чужое изменение"}`), 404)
	if got := decode[generated.Error](t, missing).Message; got != "Заявка не найдена" {
		t.Fatalf("unexpected not found response: %q", got)
	}
	if response := send(t, server, "GET", "/api/v1/applications?userId=bob&filter=", "bob-token", "", nil, 200); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("another user saw the application: %s", response.Body)
	}

	execSQL(t, db, "UPDATE user_data SET department = 'Кафедра 2' WHERE user_id = 'alice'")
	execSQL(t, db, "UPDATE applications SET status = 'on_work' WHERE id = ?", created.ID)
	contentType, body = form(t)
	second := decode[generated.Application](t, send(t, server, "PUT", putPath, "alice-token", contentType, body, 200))
	if second.ID <= created.ID || second.Status != "submitted" || second.Documents == nil || len(second.Documents) != 0 {
		t.Fatalf("unexpected application without documents: %+v", second)
	}
	all := decode[[]generated.Application](t, send(t, server, "GET", listPath, "alice-token", "", nil, 200))
	if len(all) != 2 || all[0].ID != second.ID || all[1].ID != created.ID || all[1].Summary != updated.Summary {
		t.Fatalf("unexpected list: %+v", all)
	}
	filtered := decode[[]generated.Application](t, send(t, server, "GET", listPath+"on_work", "alice-token", "", nil, 200))
	if len(filtered) != 1 || filtered[0].ID != created.ID || filtered[0].Department != "Кафедра 2" ||
		!filtered[0].Story[1].Done || filtered[0].Story[2].Done {
		t.Fatalf("unexpected status filter result: %+v", filtered)
	}
}

func TestLoginIssuesAndReplacesTemporaryToken(t *testing.T) {
	server, db, _ := testServer(t)
	const loginPath = "/api/v1/auth/login"
	const profilePath = "/api/v1/personal-data?userId=alice"
	send(t, server, "POST", loginPath, "", "application/json", strings.NewReader(`{"login":"alice","password":"wrong"}`), 401)
	send(t, server, "POST", loginPath, "", "application/json", strings.NewReader(`{"login":" ","password":"test-password"}`), 400)
	login := func() generated.LoginResponse {
		t.Helper()
		response := send(t, server, "POST", loginPath, "", "application/json",
			strings.NewReader(`{"login":"alice","password":"test-password"}`), 200)
		if response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("login response must not be cached")
		}
		return decode[generated.LoginResponse](t, response)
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
	if storedHash != digest(first.Token) {
		t.Fatal("database must store only a digest of the session token")
	}

	send(t, server, "GET", profilePath, first.Token, "", nil, 200)
	send(t, server, "GET", "/api/v1/personal-data?userId=bob", first.Token, "", nil, 403)
	send(t, server, "GET", "/api/v1/personal-data", first.Token, "", nil, 400)
	second := login()
	send(t, server, "GET", profilePath, first.Token, "", nil, 401)
	send(t, server, "GET", profilePath, second.Token, "", nil, 200)
	execSQL(t, db, "UPDATE users SET auth_token_expires_at = ? WHERE id = 'alice'", time.Now().Add(-time.Second).Unix())
	send(t, server, "GET", profilePath, second.Token, "", nil, 401)
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func TestValidationAndAuthorization(t *testing.T) {
	server, _, objects := testServer(t)
	for _, tc := range []struct {
		method, path, token, body string
		want                      int
	}{
		{"GET", "/applications?userId=alice&filter=", "", "", 401},
		{"GET", "/personal-data?userId=alice", "unknown", "", 401},
		{"GET", "/personal-data?userId=bob", "alice-token", "", 403},
		{"GET", "/applications?userId=bob&filter=", "alice-token", "", 403},
		{"GET", "/personal-data?userId=missing", "missing-token", "", 404},
		{"GET", "/applications?userId=alice", "alice-token", "", 404},
		{"GET", "/applications?userId=alice&filter=wrong", "alice-token", "", 400},
		{"GET", "/applications?filter=", "alice-token", "", 400},
		{"GET", "/personal-data?userId=%20", "alice-token", "", 400},
		{"PATCH", "/applications/0?userId=alice", "alice-token", `{"title":"Test"}`, 400},
		{"PATCH", "/applications/1?userId=alice", "alice-token", `{}`, 400},
		{"PATCH", "/applications/1?userId=alice", "alice-token", `{"status":"approved"}`, 400},
		{"PATCH", "/applications/1?userId=alice", "alice-token", `{"title":null}`, 400},
		{"PATCH", "/applications/1?userId=alice", "alice-token", `{"email":"alice@example.org"}`, 400},
	} {
		t.Run(tc.method+" "+tc.path+tc.body, func(t *testing.T) {
			response := send(t, server, tc.method, "/api/v1"+tc.path, tc.token, "application/json", strings.NewReader(tc.body), tc.want)
			if tc.want == 401 && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("missing Bearer challenge: %v", response.Header())
			}
		})
	}
	for _, tc := range []struct {
		name, path, token string
		files             []string
		want              int
	}{
		{"wrong owner", "bob", "alice-token", []string{"%PDF-1.7"}, 403},
		{"invalid document", "alice", "alice-token", []string{"%PDF-1.7", "unsupported"}, 400},
		{"oversized document", "alice", "alice-token", []string{strings.Repeat("x", model.MaxDocumentSize+1)}, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			contentType, body := form(t, tc.files...)
			send(t, server, "PUT", "/api/v1/applications?userId="+tc.path, tc.token, contentType, body, tc.want)
			if len(objects) != 0 {
				t.Fatalf("invalid request left objects in storage: %d", len(objects))
			}
		})
	}
}

func TestCreateRollsBackWhenDocumentMetadataCannotBeSaved(t *testing.T) {
	server, db, objects := testServer(t)
	execSQL(t, db, `CREATE TRIGGER reject_document BEFORE INSERT ON application_documents
		BEGIN SELECT RAISE(ABORT, 'test write failure'); END`)
	contentType, body := form(t, "%PDF-1.7")
	response := send(t, server, "PUT", "/api/v1/applications?userId=alice", "alice-token", contentType, body, 500)
	if got := decode[generated.Error](t, response).Message; got != "Внутренняя ошибка сервера" {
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

func testServer(t *testing.T) (http.Handler, *sql.DB, testObjects) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	execSQL(t, db, "PRAGMA foreign_keys = ON")
	for _, filename := range []string{"20261210100000_initial.sql", "20261210110000_add_user_session.sql"} {
		migration, err := os.ReadFile(filepath.Join("../../migrations", filename))
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(migration), "-- +goose Down")
		execSQL(t, db, up)
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	execSQL(t, db, `INSERT INTO users (id, login, password_hash, auth_token_hash, auth_token_expires_at)
		VALUES ('alice', 'alice', ?, ?, ?), ('bob', 'bob', NULL, ?, ?), ('missing', 'missing', NULL, ?, ?)`,
		string(passwordHash), digest("alice-token"), time.Now().Add(time.Hour).Unix(),
		digest("bob-token"), time.Now().Add(time.Hour).Unix(), digest("missing-token"), time.Now().Add(time.Hour).Unix())
	execSQL(t, db, `INSERT INTO user_data (user_id,name,surname,role,department,email,term) VALUES
		('alice','Алиса','Иванова','Доцент','Кафедра 1','alice@example.org','Осень'),
		('bob','Борис','Петров','Доцент','Кафедра 2','bob@example.org','Осень')`)
	repo, err := repository.OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	objects := make(testObjects)
	server, err := api.NewServer(api.UseCases{
		Register:          register.New(repo),
		CheckLogin:        checklogin.New(repo),
		Sessions:          session.New(repo),
		ListApplications:  listapplications.New(repo),
		ReadProfile:       getprofile.New(repo),
		CreateApplication: putapplication.New(repo, objects),
		EditApplication:   patchapplication.New(repo),
	})
	if err != nil {
		t.Fatal(err)
	}
	return server, db, objects
}

func execSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func send(t *testing.T, server http.Handler, method, path, token, contentType string, body io.Reader, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got %d (%s), want %d", method, path, response.Code, response.Body, want)
	}
	if want >= 400 && decode[generated.Error](t, response).Message == "" {
		t.Fatal("expected JSON error message")
	}
	return response
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response %s: %v", response.Body, err)
	}
	return result
}

func form(t *testing.T, files ...string) (string, io.Reader) {
	t.Helper()
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	for name, value := range map[string]string{"title": " Заявка ", "summary": "Описание"} {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	for i, content := range files {
		part, err := writer.CreateFormFile("documents", fmt.Sprintf("doc-%d", i))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return writer.FormDataContentType(), body
}

type testObjects map[string]struct{ content, contentType string }

func (s testObjects) Put(_ context.Context, key string, content io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return fmt.Errorf("upload size: got %d, want %d", len(data), size)
	}
	s[key] = struct{ content, contentType string }{string(data), contentType}
	return nil
}

func (s testObjects) Delete(_ context.Context, key string) error {
	delete(s, key)
	return nil
}

func checkObject(t *testing.T, db *sql.DB, objects testObjects, filename, content, contentType string) {
	t.Helper()
	var key, storedType string
	if err := db.QueryRow("SELECT object_key, content_type FROM application_documents WHERE original_name = ?", filename).Scan(&key, &storedType); err != nil {
		t.Fatal(err)
	}
	if storedType != contentType {
		t.Fatalf("stored document type for %s: got %q, want %q", filename, storedType, contentType)
	}
	if object := objects[key]; object.content != content || object.contentType != contentType {
		t.Fatalf("unexpected object for %s: %+v", filename, object)
	}
}

type unreadableBody struct {
	t *testing.T
}

func (b unreadableBody) Read([]byte) (int, error) {
	b.t.Fatal("request body was read after context cancellation")
	return 0, io.EOF
}

func TestInterruptedRequestStopsBeforeBodyDecoding(t *testing.T) {
	server, _, _ := testServer(t)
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
	server, _, _ := testServer(t)
	const checkPath = "/api/v1/auth/check-login?login=new-user"
	const registerPath = "/api/v1/auth/register"
	const body = `{"login":" new-user ","password":"test-password","name":"Анна","surname":"Смирнова","email":"anna@example.org"}`
	response := send(t, server, "GET", checkPath, "", "", nil, http.StatusNoContent)
	if response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected an empty, non-cacheable availability response")
	}
	send(t, server, "GET", "/api/v1/auth/check-login", "", "", nil, http.StatusBadRequest)
	send(t, server, "GET", "/api/v1/auth/check-login?login=alice", "", "", nil, http.StatusConflict)
	registered := decode[generated.RegisterResponse](t,
		send(t, server, "POST", registerPath, "", "application/json", strings.NewReader(body), http.StatusCreated))
	if registered.UserId == "" {
		t.Fatal("missing registered user ID")
	}
	send(t, server, "GET", checkPath, "", "", nil, http.StatusConflict)
	send(t, server, "POST", registerPath, "", "application/json", strings.NewReader(body), http.StatusConflict)

	session := decode[generated.LoginResponse](t,
		send(t, server, "POST", "/api/v1/auth/login", "", "application/json",
			strings.NewReader(`{"login":"new-user","password":"test-password"}`), http.StatusOK))
	if session.UserId != registered.UserId || session.Token == "" {
		t.Fatal("expected registered user to be able to log in")
	}
	profile := decode[generated.FacultyProfile](t,
		send(t, server, "GET", "/api/v1/personal-data?userId="+session.UserId, session.Token, "", nil, http.StatusOK))
	if profile.Name != "Анна Смирнова" || profile.Email != "anna@example.org" || profile.Role != "" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
}

func TestRegistrationRollsBackWhenProfileCannotBeSaved(t *testing.T) {
	server, db, _ := testServer(t)
	execSQL(t, db, `CREATE TRIGGER reject_profile BEFORE INSERT ON user_data
		BEGIN SELECT RAISE(ABORT, 'test profile write failure'); END`)
	send(t, server, "POST", "/api/v1/auth/register", "", "application/json",
		strings.NewReader(`{"login":"rollback-user","password":"test-password","name":"Анна","surname":"Смирнова","email":"anna@example.org"}`),
		http.StatusInternalServerError)
	send(t, server, "GET", "/api/v1/auth/check-login?login=rollback-user", "", "", nil, http.StatusNoContent)
}
