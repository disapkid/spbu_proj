package download_achievement_document

import (
	"context"
	"io"

	"spbu_proj/internal/domain/application"
)

type lookup func(context.Context, string, int64) (application.Document, error)

func (f lookup) AchievementDocument(ctx context.Context, userID string, id int64) (application.Document, error) {
	return f(ctx, userID, id)
}

type openObject func(context.Context, string) (io.ReadCloser, error)

func (f openObject) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return f(ctx, key)
}
