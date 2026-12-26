package get_achievement_categories

import (
	"context"
	"strings"

	"spbu_proj/internal/domain/application"
)

type UseCase struct{}

func New() *UseCase {
	return &UseCase{}
}

func (u *UseCase) Search(ctx context.Context, q string) ([]application.AchievementCategory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	categories := application.AchievementCategories()
	words := strings.Fields(normalize(q))
	if len(words) == 0 {
		return categories, nil
	}
	result := make([]application.AchievementCategory, 0, len(categories))
categoriesLoop:
	for _, c := range categories {
		text := normalize(c.Code + " " + c.Name + " " + c.DescriptionHint)
		for _, word := range words {
			if !strings.Contains(text, word) {
				continue categoriesLoop
			}
		}
		result = append(result, c)
	}
	return result, nil
}

func normalize(text string) string {
	// Accept both precomposed and decomposed Russian letters in search terms.
	text = strings.ReplaceAll(strings.ToLower(text), "ё", "е")
	text = strings.ReplaceAll(text, "е\u0308", "е")
	return strings.ReplaceAll(text, "и\u0306", "й")
}
