package get_achievement_categories

import (
	"context"

	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

type GetAchievementCategoriesHandler struct {
	search func(context.Context, string) ([]application.AchievementCategory, error)
}

func New(search func(context.Context, string) ([]application.AchievementCategory, error)) GetAchievementCategoriesHandler {
	return GetAchievementCategoriesHandler{search: search}
}

func (h GetAchievementCategoriesHandler) GetAchievementCategories(ctx context.Context, params gen.GetAchievementCategoriesParams) (gen.GetAchievementCategoriesRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q, _ := params.Q.Get()
	categories, err := h.search(ctx, q)
	if err != nil {
		return nil, err
	}
	return categoryList(categories), nil
}
