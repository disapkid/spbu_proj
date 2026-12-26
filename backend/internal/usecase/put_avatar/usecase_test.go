package put_avatar

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"testing"

	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
)

func TestPutAvatarCancellation(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	access := user.Access{AuthenticatedID: "alice", RequestedID: "alice"}

	t.Run("during image validation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		repo := &testRepository{}
		store := &cancelingStore{cancel: cancel}
		body := cancelingReader{Reader: bytes.NewReader(data.Bytes()), cancel: cancel}
		err := New(repo, store).PutAvatar(ctx, access, file.Upload{Name: "avatar.png", Size: int64(data.Len()), Body: body})
		if !errors.Is(err, context.Canceled) || store.uploadedKey != "" || len(store.deletedKeys) != 0 || repo.called {
			t.Fatalf("expected cancellation before storage access, got err=%v, uploaded=%q, deleted=%v, repo called=%t",
				err, store.uploadedKey, store.deletedKeys, repo.called)
		}
	})

	t.Run("after upload", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		repo := &testRepository{}
		store := &cancelingStore{cancel: cancel}
		upload := file.Upload{Name: "avatar.png", Size: int64(data.Len()), Body: bytes.NewReader(data.Bytes())}
		err := New(repo, store).PutAvatar(ctx, access, upload)
		if !errors.Is(err, context.Canceled) || repo.called {
			t.Fatalf("expected cancellation before ReplaceAvatar, got err=%v, repo called=%t", err, repo.called)
		}
		if store.uploadedKey == "" || len(store.deletedKeys) != 1 || store.deletedKeys[0] != store.uploadedKey || store.cleanupErr != nil {
			t.Fatalf("expected cleanup with a live context, got uploaded=%q, deleted=%v, cleanup error=%v",
				store.uploadedKey, store.deletedKeys, store.cleanupErr)
		}
	})
}
