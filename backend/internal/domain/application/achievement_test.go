package application

import (
	"errors"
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
		if category.RequiresEvidence != (code == "1005" || code == "1025") {
			t.Errorf("wrong evidence requirement for %s", code)
		}
		if got, ok := (Achievement{CategoryCode: code}).Category(); !ok || got != category {
			t.Errorf("lookup for %s returned %+v, %t", code, got, ok)
		}
	}
}

func TestApplicationValidateAchievements(t *testing.T) {
	lesson := Achievement{CategoryCode: "10051", Description: "Открытая лекция"}
	seminar := Achievement{CategoryCode: "10053", Description: "Научный семинар"}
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
	for _, code := range []string{"1005", "1025"} {
		t.Run(code, func(t *testing.T) {
			achievement := Achievement{CategoryCode: code, Description: "Результаты работы"}
			app := Application{
				Documents: []Document{doc},
				Achievements: []Achievement{
					{CategoryCode: code, Description: "Другая работа", Documents: []Document{doc}},
					achievement,
				},
			}
			if err := app.ValidateAchievements(); !errors.Is(err, domainerrors.ErrMissingEvidence) {
				t.Fatalf("application or sibling documents must not count as evidence, got %v", err)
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
