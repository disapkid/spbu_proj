package put_application

import (
	"context"
	"io"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

type testRepository struct {
	profile func(context.Context, string) (user.Profile, error)
	create  func(context.Context, string, Fields, []application.Document) (application.Application, error)
}

func (r testRepository) Profile(ctx context.Context, userID string) (user.Profile, error) {
	return r.profile(ctx, userID)
}

func (r testRepository) Create(ctx context.Context, userID string, fields Fields, documents []application.Document) (application.Application, error) {
	return r.create(ctx, userID, fields, documents)
}

type testObjectStore struct {
	put    func(context.Context, string, io.Reader, int64, string) error
	delete func(context.Context, string) error
}

func (s testObjectStore) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	return s.put(ctx, key, body, size, contentType)
}

func (s testObjectStore) Delete(ctx context.Context, key string) error {
	return s.delete(ctx, key)
}
