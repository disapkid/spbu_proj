package application

import (
	"strings"

	domainerrors "spbu_proj/internal/domain/errors"
)

type Achievement struct {
	CategoryCode string
	Description  string
	Links        []string
	Documents    []Document
}

func (a Achievement) Category() (AchievementCategory, bool) {
	for _, category := range AchievementCategories() {
		if category.Code == a.CategoryCode {
			return category, true
		}
	}
	return AchievementCategory{}, false
}

func (a Achievement) Validate() error {
	category, ok := a.Category()
	if !ok {
		return domainerrors.ErrUnknownCategory
	}
	if strings.TrimSpace(a.Description) == "" {
		return domainerrors.ErrMissingDescription
	}
	if category.RequiresEvidence && !a.hasEvidence() {
		return domainerrors.ErrMissingEvidence
	}
	return nil
}

func (a Achievement) hasEvidence() bool {
	for _, link := range a.Links {
		if strings.TrimSpace(link) != "" {
			return true
		}
	}
	for _, doc := range a.Documents {
		if strings.TrimSpace(doc.Name) != "" && doc.Size > 0 {
			return true
		}
	}
	return false
}
