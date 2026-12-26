package drafts

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"slices"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
)

type ObjectStore interface {
	Put(ctx context.Context, key string, content io.Reader, size int64, contentType string) error
	Delete(ctx context.Context, key string) error
}

func PrepareAchievements(content *application.Draft, current []application.Achievement, uploads [][]file.Upload) error {
	content.Achievements = slices.Clone(content.Achievements)
	achievements := content.Achievements
	available := make(map[int64]application.Document)
	for _, achievement := range current {
		for _, doc := range achievement.Documents {
			available[doc.ID] = doc
		}
	}
	var total int64
	for i := range achievements {
		a := &achievements[i]
		if err := a.PrepareDraft(); err != nil {
			return fmt.Errorf("достижение №%d: %w", i+1, err)
		}

		requested := a.Documents
		a.Documents = make([]application.Document, 0, len(requested)+len(uploads[i]))
		for _, ref := range requested {
			doc, ok := available[ref.ID]
			if !ok {
				return domainerrors.ErrInvalidDraftDocument
			}
			delete(available, ref.ID)
			total += doc.Size
			a.Documents = append(a.Documents, doc)
		}
		for _, upload := range uploads[i] {
			if upload.Size <= 0 || upload.Size > application.MaxDocumentSize {
				return domainerrors.ErrInvalidDocumentSize
			}
			total += upload.Size
			a.Documents = append(a.Documents, application.Document{
				Key: "achievements/" + rand.Text(), Name: upload.Name, ContentType: upload.ContentType, Size: upload.Size,
			})
		}
		if total > application.MaxDocumentsSize {
			return domainerrors.ErrInvalidDocumentsSize
		}
	}
	return nil
}

// SaveWithDocuments uploads new files only after validation. The database write
// decides whether to retire the previous files or roll back the new uploads.
func SaveWithDocuments[T any](ctx context.Context, objects ObjectStore, content application.Draft, uploads [][]file.Upload, save func() (T, []string, error)) (result T, err error) {
	var uploaded []string
	defer func() {
		if err != nil {
			DeleteObjects(ctx, objects, uploaded)
		}
	}()
	for i, files := range uploads {
		documents := content.Achievements[i].Documents
		newDocuments := documents[len(documents)-len(files):]
		for j, upload := range files {
			if err := ctx.Err(); err != nil {
				return result, err
			}
			key := newDocuments[j].Key
			uploaded = append(uploaded, key)
			if err := objects.Put(ctx, key, upload.Body, upload.Size, upload.ContentType); err != nil {
				return result, fmt.Errorf("upload achievement document: %w", err)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	result, removed, err := save()
	if err != nil {
		return result, err
	}
	DeleteObjects(ctx, objects, removed)
	return result, nil
}
