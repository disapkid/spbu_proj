package put_application_draft

import (
	"context"
	"io"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

type testRepository struct {
	current application.Draft
	save    func(context.Context, string, application.Draft) (application.Draft, []string, error)
}

func (r testRepository) Profile(_ context.Context, id string) (user.Profile, error) {
	return user.Profile{ID: id}, nil
}

func (r testRepository) LoadDraft(context.Context, string) (application.Draft, error) {
	return r.current, nil
}

func (r testRepository) SaveDraft(ctx context.Context, id string, draft application.Draft) (application.Draft, []string, error) {
	return r.save(ctx, id, draft)
}

type testObjectStore struct {
	put    func(context.Context, string, io.Reader, int64, string) error
	delete func(context.Context, string) error
}

func (o testObjectStore) Put(ctx context.Context, key string, body io.Reader, size int64, mime string) error {
	return o.put(ctx, key, body, size, mime)
}

func (o testObjectStore) Delete(ctx context.Context, key string) error {
	return o.delete(ctx, key)
}
