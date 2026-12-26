package request

import (
	"strings"

	domainerrors "spbu_proj/internal/domain/errors"
)

func ValidateApplicationChanges(title, summary *string) error {
	if title == nil && summary == nil {
		return domainerrors.ErrNoChanges
	}
	if title != nil {
		*title = strings.TrimSpace(*title)
		if *title == "" {
			return domainerrors.ErrEmptyTitle
		}
	}
	if summary != nil {
		*summary = strings.TrimSpace(*summary)
		if *summary == "" {
			return domainerrors.ErrEmptySummary
		}
	}
	return nil
}
