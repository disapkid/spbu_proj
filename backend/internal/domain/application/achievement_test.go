package application

import (
	"errors"
	"slices"
	"strings"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
)

func TestAchievementCategories(t *testing.T) {
	want := map[string]struct{ name, hint string }{
		"10051":  {"открытого занятия", "теме и дате"},
		"10053":  {"научных семинаров", "роли премируемого"},
		"60011":  {"Подготовка обучающихся", "копия диплома"},
		"60017":  {"Включение студента", "номере приказа о включении"},
		"70073":  {"члена жюри", "составе жюри"},
		"7006.1": {"Экспертные и экспертно-аналитические работы", "Перечень исполненных поручений"},
		"7006.2": {"Высокое качество", "Оценочное мнение"},
		"7006.3": {"экспертных советах", "Документы о формировании"},
		"7006.4": {"культурно-массовых", "Номер регистрационной карточки"},
		"7006.5": {"просветительских", "Номер регистрационной карточки"},
		"7006.6": {"научных и экспертных мероприятий", "Номер регистрационной карточки"},
		"7006.7": {"документационном обеспечении", "Перечень поручений"},
		"1005":   {"", "руководителем ВКР"},
		"1025":   {"Учебная работа", "номер протокола заседания ГЭК"},
	}
	categories := AchievementCategories()
	if len(categories) != len(want) {
		t.Fatalf("got %d categories, want %d", len(categories), len(want))
	}
	for _, category := range categories {
		code := category.Code
		text, ok := want[code]
		if !ok {
			t.Fatalf("unexpected or repeated code %q", code)
		}
		delete(want, code)
		if !strings.Contains(category.Name, text.name) || (code == "1005" && category.Name != "") ||
			!strings.Contains(category.DescriptionHint, text.hint) {
			t.Errorf("wrong name or hint for %s: %+v", code, category)
		}
		if got, ok := (Achievement{CategoryCode: code}).Category(); !ok || got != category {
			t.Errorf("lookup for %s returned %+v, %t", code, got, ok)
		}
	}
}

func TestApplicationValidateAchievements(t *testing.T) {
	lesson := Achievement{CategoryCode: "10051", Description: "Открытая лекция", Links: []string{"123"}}
	seminar := Achievement{CategoryCode: "10053", Description: "Научный семинар", Links: []string{"https://example.org"}}
	for _, tc := range []struct {
		name         string
		achievements []Achievement
		want         error
	}{
		{"empty", nil, domainerrors.ErrNoAchievements},
		{"single", []Achievement{lesson}, nil},
		{"multiple", []Achievement{lesson, seminar}, nil},
		{"missing category", []Achievement{{Description: "Лекция"}}, domainerrors.ErrUnknownCategory},
		{"unknown category", []Achievement{lesson, {CategoryCode: "7006.8", Description: "Доклад"}}, domainerrors.ErrUnknownCategory},
		{"inexact code", []Achievement{{CategoryCode: "7006.10", Description: "Доклад"}}, domainerrors.ErrUnknownCategory},
		{"blank description", []Achievement{lesson, {CategoryCode: "7006.1", Description: " \t"}}, domainerrors.ErrMissingDescription},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := Application{Achievements: tc.achievements}
			if err := app.ValidateAchievements(); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestAchievementEvidence(t *testing.T) {
	doc := Document{Name: "report.pdf", Size: 1024}
	for _, category := range AchievementCategories() {
		code := category.Code
		t.Run(code, func(t *testing.T) {
			achievement := Achievement{CategoryCode: code, Description: "Результаты работы"}
			app := Application{
				Achievements: []Achievement{
					{CategoryCode: code, Description: "Другая работа", Documents: []Document{doc}},
					achievement,
				},
			}
			if err := app.ValidateAchievements(); !errors.Is(err, domainerrors.ErrMissingEvidence) {
				t.Fatalf("sibling documents must not count as evidence, got %v", err)
			}
			achievement.Links = []string{"  "}
			achievement.Documents = []Document{{Name: "empty.pdf"}, {Size: 1024}}
			if err := achievement.Validate(); !errors.Is(err, domainerrors.ErrMissingEvidence) {
				t.Fatalf("empty evidence: got %v", err)
			}
			achievement.Documents = nil
			achievement.Links = []string{"https://example.org/report"}
			if err := achievement.Validate(); err != nil {
				t.Fatalf("link only: %v", err)
			}
			achievement.Links = nil
			achievement.Documents = []Document{doc}
			if err := achievement.Validate(); err != nil {
				t.Fatalf("document only: %v", err)
			}
		})
	}
}

func TestEvidenceLinks(t *testing.T) {
	for _, link := range []string{"123", "1.-", "12-3.4", "HTTP://example.org", "https://example.org/#a%01b", "https://пример.рф/a?q=1#b",
		"http://[::1]:65535/a%20b?q=%25", "https://[2001:db8::7]/", "https://192.0.2.255:443/", "https://123.example.org/"} {
		a := Achievement{Links: []string{" ", " " + link + " ", "", "12.3"}}
		if err := a.PrepareDraft(); err != nil || !slices.Equal(a.Links, []string{link, "12.3"}) {
			t.Errorf("prepare %q: got %v, %v", link, a.Links, err)
		}
		a.CategoryCode, a.Description = "1025", "Занятие"
		if err := a.Validate(); err != nil {
			t.Errorf("submit %q: %v", link, err)
		}
	}
	for _, link := range []string{"12", "--.", "12а", "1 2", "+12", "example.org", "javascript:alert(1)", "ftp://host",
		"http:///path", "https://:80", "https://host:65536", "https://host/a b", "https://host\\a", "https://host/%xy", "https://example.org/#a\x01b", "https://example.org/#a\x7fb",
		"https://[not-ip]/", "https://host/?q=%xy", "https://[127.0.0.1]/"} {
		a := Achievement{CategoryCode: "10051", Description: "Доклад", Links: []string{"123", link},
			Documents: []Document{{Name: "report.pdf", Size: 123}}}
		if !errors.Is(a.PrepareDraft(), domainerrors.ErrInvalidEvidenceLink) || !errors.Is(a.Validate(), domainerrors.ErrInvalidEvidenceLink) {
			t.Errorf("invalid link %q must fail even with other evidence", link)
		}
	}
}

func TestInvalidHostCannotServeAsOnlyEvidence(t *testing.T) {
	for _, link := range []string{"https://example.org]/", "https://ex<ample.org/", "https://ex>ample.org/",
		"https://256.0.0.1/", "https://127.1/", "https://0x7f000001/", "https://%65xample.org/",
		"https://%FF.example/", "https://%C2%A0.example/", "https://\u200b/", "https://\uff1c.example/", "https://host:123:456/"} {
		a := Achievement{CategoryCode: "10051", Description: "Доклад", Links: []string{link}}
		if err := a.PrepareDraft(); !errors.Is(err, domainerrors.ErrInvalidEvidenceLink) {
			t.Errorf("save %q: got %v", link, err)
		}
		if err := a.Validate(); !errors.Is(err, domainerrors.ErrInvalidEvidenceLink) {
			t.Errorf("submit %q: got %v", link, err)
		}
	}
}

func TestPrepareIncompleteDraft(t *testing.T) {
	for _, a := range []Achievement{{}, {CategoryCode: "1025"}, {CategoryCode: "1005", Description: "Описание"}} {
		if err := a.PrepareDraft(); err != nil || a.Validate() == nil {
			t.Errorf("incomplete draft %+v should save but not submit, got %v", a, err)
		}
	}
	a := Achievement{CategoryCode: "7006.8"}
	if !errors.Is(a.PrepareDraft(), domainerrors.ErrUnknownCategory) {
		t.Fatal("accepted unsupported category")
	}
}
