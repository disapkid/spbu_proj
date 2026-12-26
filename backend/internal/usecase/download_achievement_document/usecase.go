package download_achievement_document

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

type Repository interface {
	AchievementDocument(ctx context.Context, userID string, documentID int64) (application.Document, error)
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

func (u *UseCase) Download(ctx context.Context, userID string, documentID int64) ([]byte, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	doc, err := u.repo.AchievementDocument(ctx, userID, documentID)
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
	defer body.Close()
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	// Ogen writes 200 before copying the body. Verify this bounded object first.
	if doc.Size < 1 || doc.Size > application.MaxDocumentSize {
		return nil, "", errors.New("invalid stored achievement document size")
	}
	data, err := io.ReadAll(io.LimitReader(body, doc.Size+1))
	if err != nil {
		return nil, "", fmt.Errorf("read achievement document: %w", err)
	}
	if int64(len(data)) != doc.Size {
		return nil, "", errors.New("achievement document size mismatch")
	}
	return data, doc.Name, nil
}
