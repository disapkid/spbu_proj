package get_achievement_categories_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	handler "spbu_proj/internal/api/get_achievement_categories"
	"spbu_proj/internal/api/internal/apitest"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).GetAchievementCategories(ctx, gen.GetAchievementCategoriesParams{}); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestCatalogSearch(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const path = "/api/v1/achievement-categories"
	apitest.Send(t, server, "GET", path, "", "", nil, 401)
	all := apitest.Decode[[]gen.AchievementCategory](t, apitest.Send(t, server, "GET", path, "admin-token", "", nil, 200))
	if len(all) != 14 {
		t.Fatalf("got %d categories", len(all))
	}
	query := url.QueryEscape("ТЕМЕ 10051 ОТКРЫТОГО")
	result := apitest.Decode[[]gen.AchievementCategory](t, apitest.Send(t, server, "GET", path+"?q="+query, "alice-token", "", nil, 200))
	if len(result) != 1 || result[0].Code != "10051" || result[0].DescriptionHint == "" || result[0].Name == "" {
		t.Fatalf("search result: %+v", result)
	}
	if empty := apitest.Send(t, server, "GET", path+"?q=0000000", "alice-token", "", nil, 200); empty.Body.String() != "[]" {
		t.Fatalf("unexpected result for unknown code: %s", empty.Body)
	}
}
