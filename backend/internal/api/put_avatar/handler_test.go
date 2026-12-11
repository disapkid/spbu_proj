package put_avatar_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"testing"

	"spbu_proj/internal/api/internal/apitest"
	putavatar "spbu_proj/internal/api/put_avatar"
	gen "spbu_proj/internal/generated"
)

func avatarImage(t *testing.T, format string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var data bytes.Buffer
	var err error
	if format == "png" {
		err = png.Encode(&data, img)
	} else {
		err = jpeg.Encode(&data, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func avatarForm(t *testing.T, name string, data io.Reader) (string, io.Reader) {
	t.Helper()
	body := new(bytes.Buffer)
	w := multipart.NewWriter(body)
	if name != "" {
		f, err := w.CreateFormFile("avatar", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(f, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return w.FormDataContentType(), body
}

func TestPutAvatar(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	const path = "/api/v1/personal-data/avatar"
	pngData, jpegData := avatarImage(t, "png"), avatarImage(t, "jpeg")
	for _, tc := range []struct {
		name, mime string
		data       []byte
	}{
		{"first.png", "image/png", pngData},
		{"next.JPG", "image/jpeg", jpegData},
		{"last.jpeg", "image/jpeg", jpegData},
	} {
		ct, body := avatarForm(t, tc.name, bytes.NewReader(tc.data))
		apitest.Send(t, server, "PUT", path+"?userId=alice", "alice-token", ct, body, 204)
		response := apitest.Send(t, server, "GET", path+"?userId=alice", "alice-token", "", nil, 200)
		if response.Header().Get("Content-Type") != tc.mime || !bytes.Equal(response.Body.Bytes(), tc.data) {
			t.Fatal("expected current avatar with its original bytes and type")
		}
		var key, name, mime string
		var size int
		err := db.QueryRow("SELECT object_key, original_name, content_type, size_bytes FROM avatars WHERE user_id = 'alice'").Scan(&key, &name, &mime, &size)
		if err != nil || name != tc.name || mime != tc.mime || size != len(tc.data) {
			t.Fatalf("unexpected metadata: %s %s %d (%v)", name, mime, size, err)
		}
		if len(objects) != 1 || objects[key].Content != string(tc.data) || objects[key].ContentType != tc.mime {
			t.Fatal("expected only the current avatar in object storage")
		}
	}
	for _, tc := range []struct {
		name, user, token string
		data              []byte
		status            int
	}{
		{"empty.png", "alice", "alice-token", nil, 400},
		{"", "alice", "alice-token", nil, 400},
		{"fake.png", "alice", "alice-token", []byte("not an image"), 400},
		{"wrong.jpg", "alice", "alice-token", pngData, 400},
		{"wrong.gif", "alice", "alice-token", pngData, 400},
		{"a.png", "alice", "", pngData, 401},
		{"a.png", "alice", "bob-token", pngData, 403},
		{"a.png", "missing", "missing-token", pngData, 404},
	} {
		ct, body := avatarForm(t, tc.name, bytes.NewReader(tc.data))
		apitest.Send(t, server, "PUT", path+"?userId="+tc.user, tc.token, ct, body, tc.status)
	}
	// Fail the insert after the repository removes the previous row.
	apitest.ExecSQL(t, db, "CREATE TRIGGER reject_avatar BEFORE INSERT ON avatars BEGIN SELECT RAISE(ABORT, 'rejected'); END")
	ct, body := avatarForm(t, "replacement.png", bytes.NewReader(pngData))
	apitest.Send(t, server, "PUT", path+"?userId=alice", "alice-token", ct, body, 500)
	var key string
	if err := db.QueryRow("SELECT object_key FROM avatars WHERE user_id = 'alice' AND original_name = 'last.jpeg'").Scan(&key); err != nil || len(objects) != 1 || objects[key].Content != string(jpegData) {
		t.Fatalf("failed replacement did not preserve the previous avatar: %v", err)
	}
}

func TestPutAvatarSizeLimit(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const limit = 40_000_000
	data := make([]byte, limit+(2<<20))
	copy(data, avatarImage(t, "png"))
	for _, tc := range []struct{ size, status int }{{limit, 204}, {limit + 1, 413}, {len(data), 413}} {
		ct, body := avatarForm(t, "photo.png", bytes.NewReader(data[:tc.size]))
		apitest.Send(t, server, "PUT", "/api/v1/personal-data/avatar?userId=alice", "alice-token", ct, body, tc.status)
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := putavatar.New(nil).PutAvatar(ctx, nil, gen.PutAvatarParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
