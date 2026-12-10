package put_application

import (
	"bytes"
	"context"
	"io"
	"strings"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type PutApplicationHandler struct {
	putApplication func(context.Context, model.UserAccess, model.Fields, []model.Upload) (model.Application, error)
}

func New(putApplication func(context.Context, model.UserAccess, model.Fields, []model.Upload) (model.Application, error)) PutApplicationHandler {
	return PutApplicationHandler{putApplication: putApplication}
}

func (h PutApplicationHandler) PutApplication(ctx context.Context, req *gen.ApplicationCreateMultipart, params gen.PutApplicationParams) (gen.PutApplicationRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fields, uploads := dto.ApplicationCreate(req)
	if err := request.ValidateApplicationChanges(model.Changes{Title: &fields.Title, Summary: &fields.Summary}); err != nil {
		return nil, err
	}
	if err := validateUploads(ctx, uploads); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	application, err := h.putApplication(ctx, request.UserAccess(ctx, params.UserId), fields, uploads)
	if err != nil {
		return nil, err
	}
	return dto.Application(application), nil
}

func validateUploads(ctx context.Context, uploads []model.Upload) error {
	var total int64
	for _, upload := range uploads {
		if strings.TrimSpace(upload.Name) == "" {
			return domainerrors.ErrEmptyDocumentName
		}
		if upload.Size <= 0 || upload.Size > model.MaxDocumentSize {
			return domainerrors.ErrInvalidDocumentSize
		}
		total += upload.Size
		if total > model.MaxDocumentsSize {
			return domainerrors.ErrInvalidDocumentsSize
		}
	}

	for i := range uploads {
		if err := ctx.Err(); err != nil {
			return err
		}
		upload := &uploads[i]
		header := make([]byte, min(int64(512), upload.Size))
		_, readErr := io.ReadFull(upload.Body, header)
		if err := ctx.Err(); err != nil {
			return err
		}
		if readErr != nil {
			return domainerrors.ErrInvalidRequest
		}
		switch {
		case bytes.HasPrefix(header, []byte("%PDF-")):
			upload.ContentType = "application/pdf"
		case bytes.HasPrefix(header, []byte("\x89PNG\r\n\x1a\n")):
			upload.ContentType = "image/png"
		case bytes.HasPrefix(header, []byte("\xff\xd8\xff")):
			upload.ContentType = "image/jpeg"
		default:
			return domainerrors.ErrInvalidDocumentType
		}
		upload.Body = io.MultiReader(bytes.NewReader(header), upload.Body)
	}
	return nil
}
