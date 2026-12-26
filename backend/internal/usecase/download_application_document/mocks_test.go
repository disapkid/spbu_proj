package download_application_document

import (
	"context"

	"spbu_proj/internal/domain/application"
)

type cancelingRepository struct {
	cancel context.CancelFunc
}

func (r cancelingRepository) AccessibleDocument(_ context.Context, _ string, _, _ int64) (application.Document, error) {
	r.cancel()
	return application.Document{Key: "file"}, nil
}
