package put_avatar

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
)

type Repository interface {
	ReplaceAvatar(ctx context.Context, userID string, avatar user.Avatar) (previousKey string, err error)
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

func (u *UseCase) PutAvatar(ctx context.Context, access user.Access, upload file.Upload) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := access.Validate(); err != nil {
		return err
	}
	if upload.Size > user.MaxAvatarSize {
		return domainerrors.ErrAvatarTooLarge
	}
	if upload.Size <= 0 || upload.Body == nil {
		return domainerrors.ErrInvalidAvatar
	}

	var expectedFormat string
	switch strings.ToLower(filepath.Ext(upload.Name)) {
	case ".png":
		expectedFormat = "png"
	case ".jpg", ".jpeg":
		expectedFormat = "jpeg"
	default:
		return domainerrors.ErrInvalidAvatar
	}
	var header bytes.Buffer
	_, format, err := image.DecodeConfig(io.TeeReader(upload.Body, &header))
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil || format != expectedFormat {
		return domainerrors.ErrInvalidAvatar
	}
	avatar := user.Avatar{Key: "avatars/" + rand.Text(), Name: upload.Name, Size: upload.Size, ContentType: "image/" + format}
	content := io.MultiReader(&header, upload.Body)
	if err := u.objects.Put(ctx, avatar.Key, content, avatar.Size, avatar.ContentType); err != nil {
		u.deleteObject(ctx, avatar.Key)
		return fmt.Errorf("upload avatar: %w", err)
	}
	if err := ctx.Err(); err != nil {
		u.deleteObject(ctx, avatar.Key)
		return err
	}
	previousKey, err := u.repo.ReplaceAvatar(ctx, access.AuthenticatedID, avatar)
	if err != nil {
		u.deleteObject(ctx, avatar.Key)
		return err
	}
	if previousKey != "" {
		u.deleteObject(ctx, previousKey)
	}
	return nil
}

func (u *UseCase) deleteObject(ctx context.Context, key string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := u.objects.Delete(cleanupCtx, key); err != nil {
		slog.ErrorContext(cleanupCtx, "delete unused avatar", "key", key, "error", err)
	}
}
