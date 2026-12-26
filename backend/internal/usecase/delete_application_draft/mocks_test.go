package delete_application_draft

import "context"

type discard func(context.Context, string, string) ([]string, error)

func (f discard) DiscardDraft(ctx context.Context, userID, revision string) ([]string, error) {
	return f(ctx, userID, revision)
}

type deleteObject func(context.Context, string) error

func (f deleteObject) Delete(ctx context.Context, key string) error {
	return f(ctx, key)
}
