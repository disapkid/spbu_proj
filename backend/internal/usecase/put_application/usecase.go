package put_application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type Repository interface {
	Profile(ctx context.Context, userID string) (model.Profile, error)
	Create(ctx context.Context, userID string, fields model.Fields, documents []model.Document) (model.Application, error)
}

type ObjectStore interface {
	Put(ctx context.Context, key string, content io.Reader, size int64, contentType string) error
	Delete(ctx context.Context, key string) error
}

type UseCase struct {
	repo    Repository
	objects ObjectStore
}

func New(repo Repository, objects ObjectStore) *UseCase {
	return &UseCase{repo: repo, objects: objects}
}

func (u *UseCase) PutApplication(ctx context.Context, access model.UserAccess, fields model.Fields, uploads []model.Upload) (_ model.Application, err error) {
	if err := ctx.Err(); err != nil {
		return model.Application{}, err
	}
	if err := access.Validate(); err != nil {
		return model.Application{}, err
	}
	profile, err := u.repo.Profile(ctx, access.AuthenticatedID)
	if err != nil {
		if errors.Is(err, domainerrors.ErrProfileNotFound) {
			return model.Application{}, domainerrors.ErrMissingProfile
		}
		return model.Application{}, err
	}

	if profile.IsAdmin() {
		return model.Application{}, domainerrors.ErrAdminCannotSubmit
	}

	documents := make([]model.Document, 0, len(uploads))
	defer func() {
		if err == nil || len(documents) == 0 {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		for _, doc := range documents {
			if cleanupErr := u.objects.Delete(cleanupCtx, doc.Key); cleanupErr != nil {
				err = fmt.Errorf("create application failed (%v); delete uploaded object %s: %w", err, doc.Key, cleanupErr)
			}
		}
	}()

	for _, upload := range uploads {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return model.Application{}, ctxErr
		}
		doc := model.Document{Key: "applications/" + rand.Text(), Name: upload.Name, Size: upload.Size, ContentType: upload.ContentType}
		documents = append(documents, doc)
		if err := u.objects.Put(ctx, doc.Key, upload.Body, doc.Size, doc.ContentType); err != nil {
			return model.Application{}, fmt.Errorf("upload document: %w", err)
		}
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return model.Application{}, ctxErr
	}
	return u.repo.Create(ctx, access.AuthenticatedID, fields, documents)
}
