package download_application_document

import (
	"context"
	"errors"
	"io"
	"io/fs"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

type Repository interface {
	AccessibleDocument(ctx context.Context, userID string, applicationID, documentID int64) (application.Document, error)
}

type ObjectStore interface {
	Open(context.Context, string) (io.ReadCloser, error)
}

type UseCase struct {
	repo    Repository
	objects ObjectStore
}

func New(repo Repository, objects ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) Download(ctx context.Context, userID string, applicationID, documentID int64) (io.ReadCloser, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	doc, err := u.repo.AccessibleDocument(ctx, userID, applicationID, documentID)
	if err != nil {
		return nil, "", err
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	body, err := u.objects.Open(ctx, doc.Key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", domainerrors.ErrDocumentNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return body, doc.Name, nil
}
