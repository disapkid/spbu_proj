package response

import (
	"slices"
	"testing"
	"time"

	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func TestApplicationStory(t *testing.T) {
	date := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		status            application.Status
		reviewed, decided bool
		decision          string
	}{
		{application.Submitted, false, false, "Итоговое решение"},
		{application.OnWork, true, false, "Итоговое решение"},
		{application.Approved, true, true, "Одобрено"},
		{application.Rejected, true, true, "Отклонено"},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			got := Application(application.Application{Date: date, Status: tc.status})
			want := []gen.ApplicationStoryStep{
				{Date: gen.NewNilDate(date), Label: "Заявка подана", Note: "Заявка зарегистрирована", Done: true},
				{Date: gen.NilDate{Null: true}, Label: "Рассмотрение комиссией", Done: tc.reviewed},
				{Date: gen.NilDate{Null: true}, Label: tc.decision, Done: tc.decided},
			}
			if !slices.Equal(got.Story, want) {
				t.Fatalf("got story %+v, want %+v", got.Story, want)
			}
		})
	}
}
