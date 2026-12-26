package download_achievement_document

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/iotest"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

func TestDownloadStopsBeforeObjectStore(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := lookup(func(_ context.Context, userID string, id int64) (application.Document, error) {
		if id != 1 || userID != "alice" {
			return application.Document{}, domainerrors.ErrDocumentNotFound
		}
		cancel()
		return application.Document{Key: "key"}, nil
	})
	if _, _, err := New(repo, nil).Download(ctx, "bob", 1); !errors.Is(err, domainerrors.ErrDocumentNotFound) {
		t.Fatalf("denied document: %v", err)
	}
	if _, _, err := New(repo, nil).Download(ctx, "alice", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled after lookup: %v", err)
	}
	if _, _, err := New(nil, nil).Download(ctx, "alice", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled before lookup: %v", err)
	}
}

func TestDownloadMissingObject(t *testing.T) {
	repo := lookup(func(context.Context, string, int64) (application.Document, error) {
		return application.Document{Key: "stored"}, nil
	})
	objects := openObject(func(_ context.Context, key string) (io.ReadCloser, error) {
		if key != "stored" {
			t.Fatalf("unexpected key %q", key)
		}
		return nil, fs.ErrNotExist
	})
	if _, _, err := New(repo, objects).Download(t.Context(), "alice", 1); !errors.Is(err, domainerrors.ErrDocumentNotFound) {
		t.Fatalf("missing object: %v", err)
	}
}

func TestDownloadRejectsReadErrorAndSizeMismatch(t *testing.T) {
	repo := lookup(func(context.Context, string, int64) (application.Document, error) {
		return application.Document{Key: "stored", Name: "test.pdf", Size: 5}, nil
	})
	for _, tc := range []struct {
		name   string
		reader io.Reader
	}{
		{"read interrupted", io.MultiReader(strings.NewReader("abc"), iotest.ErrReader(io.ErrUnexpectedEOF))},
		{"too few bytes", strings.NewReader("abcd")},
		{"too many bytes", strings.NewReader("abcdef")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			objects := openObject(func(context.Context, string) (io.ReadCloser, error) {
				return io.NopCloser(tc.reader), nil
			})
			data, name, err := New(repo, objects).Download(t.Context(), "alice", 1)
			if err == nil || data != nil || name != "" {
				t.Fatalf("returned an incomplete download: %q, %q, %v", data, name, err)
			}
		})
	}
}
