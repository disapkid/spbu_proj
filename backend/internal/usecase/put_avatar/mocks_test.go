package put_avatar

import (
	"context"
	"io"

	"spbu_proj/internal/domain/user"
)

type testRepository struct {
	called bool
}

func (r *testRepository) ReplaceAvatar(context.Context, string, user.Avatar) (string, error) {
	r.called = true
	return "", nil
}

type cancelingStore struct {
	cancel      context.CancelFunc
	uploadedKey string
	deletedKeys []string
	cleanupErr  error
}

func (s *cancelingStore) Put(_ context.Context, key string, _ io.Reader, _ int64, _ string) error {
	s.uploadedKey = key
	s.cancel()
	return nil
}

func (s *cancelingStore) Delete(ctx context.Context, key string) error {
	s.deletedKeys = append(s.deletedKeys, key)
	s.cleanupErr = ctx.Err()
	return s.cleanupErr
}

type cancelingReader struct {
	io.Reader
	cancel context.CancelFunc
}

func (r cancelingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.cancel()
	return n, err
}
