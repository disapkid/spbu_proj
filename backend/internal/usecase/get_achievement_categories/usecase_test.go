package get_achievement_categories

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestSearch(t *testing.T) {
	for _, tc := range []struct {
		q     string
		codes []string
	}{
		{"  \t", []string{"10051", "10053", "60011", "60017", "70073", "7006.1", "7006.2", "7006.3", "7006.4", "7006.5", "7006.6", "7006.7", "1005", "1025"}},
		{"ВКР", []string{"1005"}},
		{"уче\u0308ных", []string{"7006.1", "7006.2"}},
		{"  учЁных 7006\tсрочность ", []string{"7006.2"}},
		{"7006.1 срочность", nil},
	} {
		categories, err := New().Search(t.Context(), tc.q)
		if err != nil {
			t.Fatal(err)
		}
		var codes []string
		for _, category := range categories {
			codes = append(codes, category.Code)
		}
		if !slices.Equal(codes, tc.codes) {
			t.Errorf("search %q: got %v, want %v", tc.q, codes, tc.codes)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New().Search(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled search: %v", err)
	}
}
