package get_achievement_categories

import (
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func categoryList(categories []application.AchievementCategory) *gen.GetAchievementCategoriesOKApplicationJSON {
	result := make(gen.GetAchievementCategoriesOKApplicationJSON, len(categories))
	for i, c := range categories {
		result[i] = gen.AchievementCategory{Code: c.Code, Name: c.Name, DescriptionHint: c.DescriptionHint}
	}
	return &result
}
