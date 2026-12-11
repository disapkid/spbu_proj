package apitest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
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
	"spbu_proj/internal/generated"
	"spbu_proj/internal/repository"
	"spbu_proj/internal/usecase/authenticate"
	checklogin "spbu_proj/internal/usecase/check_login"
	download "spbu_proj/internal/usecase/download_application_document"
	listapplications "spbu_proj/internal/usecase/get_application_list"
	getavatar "spbu_proj/internal/usecase/get_avatar"
	getprofile "spbu_proj/internal/usecase/get_personal_data"
	"spbu_proj/internal/usecase/login"
	patchstatus "spbu_proj/internal/usecase/patch_admin_application_status"
	patchapplication "spbu_proj/internal/usecase/patch_application"
	putapplication "spbu_proj/internal/usecase/put_application"
	putavatar "spbu_proj/internal/usecase/put_avatar"
	"spbu_proj/internal/usecase/register"
)

func NewServer(t *testing.T, migrationsDir string) (http.Handler, *sql.DB, Objects) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ExecSQL(t, db, "PRAGMA foreign_keys = ON")
	for _, filename := range []string{
		"20261210100000_initial.sql",
		"20261210110000_add_user_session.sql",
		"20261210200000_add_rejected_status.sql",
		"20261211110000_user_ids_uuid.sql",
	} {
		migration, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(migration), "-- +goose Down")
		ExecSQL(t, db, up)
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ExecSQL(t, db, `INSERT INTO users (id, login, password_hash, auth_token_hash, auth_token_expires_at)
		VALUES ('alice', 'alice', ?, ?, ?), ('bob', 'bob', NULL, ?, ?), ('missing', 'missing', NULL, ?, ?), ('admin', 'admin', NULL, ?, ?)`,
		string(passwordHash), TokenDigest("alice-token"), time.Now().Add(time.Hour).Unix(),
		TokenDigest("bob-token"), time.Now().Add(time.Hour).Unix(),
		TokenDigest("missing-token"), time.Now().Add(time.Hour).Unix(),
		TokenDigest("admin-token"), time.Now().Add(time.Hour).Unix())
	ExecSQL(t, db, `INSERT INTO user_data (user_id,name,surname,role,department,email,term) VALUES
		('alice','Алиса','Иванова','Доцент','Кафедра 1','alice@example.org','Осень'),
		('bob','Борис','Петров','Доцент','Кафедра 2','bob@example.org','Осень'),
		('admin','Админ','Системы','admin','Деканат','admin@example.org','Осень')`)
	repo, err := repository.OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	objects := make(Objects)
	server, err := api.NewServer(api.UseCases{
		Register:                register.New(repo),
		CheckLogin:              checklogin.New(repo),
		Login:                   login.New(repo),
		Authenticate:            authenticate.New(repo),
		ListApplications:        listapplications.New(repo),
		ReadProfile:             getprofile.New(repo),
		DownloadDocument:        download.New(repo, objects),
		GetAvatar:               getavatar.New(repo, objects),
		PutAvatar:               putavatar.New(repo, objects),
		CreateApplication:       putapplication.New(repo, objects),
		EditApplication:         patchapplication.New(repo),
		ChangeApplicationStatus: patchstatus.New(repo),
	})
	if err != nil {
		t.Fatal(err)
	}
	return server, db, objects
}

func ExecSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func Send(t *testing.T, server http.Handler, method, path, token, contentType string, body io.Reader, want int) *httptest.ResponseRecorder {
	t.Helper()
	return SendWithRole(t, server, method, path, token, "", contentType, body, want)
}

func SendWithRole(t *testing.T, server http.Handler, method, path, token, role, contentType string, body io.Reader, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if role != "" {
		req.Header.Set("X-User-Role", role)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got %d (%s), want %d", method, path, response.Code, response.Body, want)
	}
	if want >= 400 && Decode[generated.Error](t, response).Message == "" {
		t.Fatal("expected JSON error message")
	}
	return response
}

func Decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response %s: %v", response.Body, err)
	}
	return result
}

func ApplicationForm(t *testing.T, files ...string) (string, io.Reader) {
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

type Objects map[string]struct{ Content, ContentType string }

func (s Objects) Put(_ context.Context, key string, content io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return fmt.Errorf("upload size: got %d, want %d", len(data), size)
	}
	s[key] = struct{ Content, ContentType string }{string(data), contentType}
	return nil
}

func (s Objects) Open(_ context.Context, key string) (io.ReadCloser, error) {
	object, ok := s[key]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return io.NopCloser(strings.NewReader(object.Content)), nil
}

func (s Objects) Delete(_ context.Context, key string) error {
	delete(s, key)
	return nil
}

func TokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
