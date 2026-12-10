package request

import (
	"strings"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

func ValidateApplicationChanges(changes model.Changes) error {
	if changes.Title == nil && changes.Summary == nil {
		return domainerrors.ErrNoChanges
	}
	if changes.Title != nil {
		*changes.Title = strings.TrimSpace(*changes.Title)
		if *changes.Title == "" {
			return domainerrors.ErrEmptyTitle
		}
	}
	if changes.Summary != nil {
		*changes.Summary = strings.TrimSpace(*changes.Summary)
		if *changes.Summary == "" {
			return domainerrors.ErrEmptySummary
		}
	}
	return nil
}
