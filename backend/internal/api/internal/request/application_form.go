package request

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	gen "spbu_proj/internal/generated"
)

// Distinguish missing fields from deliberately empty values in a partial draft.
type applicationPayload struct {
	Title        string  `json:"title"`
	Revision     *string `json:"revision"`
	Achievements []struct {
		CategoryCode *string   `json:"categoryCode"`
		Description  *string   `json:"description"`
		Links        []*string `json:"links"`
		DocumentIDs  []int64   `json:"documentIds"`
		FileCount    *int      `json:"fileCount"`
	} `json:"achievements"`
}

func ApplicationForm(ctx context.Context, req *gen.DraftFormMultipart) (application.Draft, [][]file.Upload, error) {
	var input applicationPayload
	decoder := json.NewDecoder(strings.NewReader(req.Payload))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Revision == nil || input.Achievements == nil {
		return application.Draft{}, nil, domainerrors.ErrInvalidRequest
	}

	draft := application.Draft{Revision: *input.Revision, Title: input.Title}
	files := make([]file.Upload, len(req.Documents))
	for i, doc := range req.Documents {
		files[i] = file.Upload{Name: doc.Name, Size: doc.Size, Body: doc.File}
	}
	uploads := make([][]file.Upload, len(input.Achievements))
	remaining := files
	for i, item := range input.Achievements {
		if item.CategoryCode == nil || item.Description == nil || item.Links == nil || item.DocumentIDs == nil ||
			item.FileCount == nil || *item.FileCount < 0 || *item.FileCount > len(remaining) {
			return application.Draft{}, nil, domainerrors.ErrInvalidRequest
		}
		achievement := application.Achievement{CategoryCode: *item.CategoryCode, Description: *item.Description}
		for _, link := range item.Links {
			if link == nil {
				return application.Draft{}, nil, domainerrors.ErrInvalidRequest
			}
			achievement.Links = append(achievement.Links, *link)
		}
		for _, id := range item.DocumentIDs {
			if id < 1 {
				return application.Draft{}, nil, domainerrors.ErrInvalidDraftDocument
			}
			achievement.Documents = append(achievement.Documents, application.Document{ID: id})
		}
		draft.Achievements = append(draft.Achievements, achievement)
		uploads[i], remaining = remaining[:*item.FileCount], remaining[*item.FileCount:]
	}
	if len(remaining) != 0 {
		return application.Draft{}, nil, domainerrors.ErrInvalidRequest
	}
	if err := validateDocumentSizes(files); err != nil {
		return application.Draft{}, nil, err
	}
	for i := range files {
		if err := validateEvidence(ctx, &files[i]); err != nil {
			return application.Draft{}, nil, err
		}
	}
	return draft, uploads, nil
}
