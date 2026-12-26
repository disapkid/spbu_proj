package response

import (
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func Application(a application.Application) *gen.Application {
	return &gen.Application{
		ID:           gen.ApplicationNumber(a.ID),
		Revision:     a.Revision,
		AuthorName:   a.AuthorName,
		Department:   a.Department,
		Status:       gen.ApplicationStatus(a.Status),
		Date:         a.Date,
		Story:        applicationStory(a),
		Achievements: achievements(a.Achievements),
	}
}

// Only the author receives the private title.
func OwnApplication(a application.Application) *gen.Application {
	result := Application(a)
	result.Title = gen.NewOptString(a.Title)
	return result
}

func Draft(d application.Draft) *gen.ApplicationDraft {
	return &gen.ApplicationDraft{
		Status:       gen.ApplicationDraftStatusDraft,
		Revision:     d.Revision,
		Title:        d.Title,
		Achievements: achievements(d.Achievements),
	}
}

func achievements(items []application.Achievement) []gen.Achievement {
	result := make([]gen.Achievement, len(items))
	for i, a := range items {
		result[i] = gen.Achievement{
			CategoryCode: a.CategoryCode, Description: a.Description,
			Links: append([]string{}, a.Links...), Documents: documents(a.Documents),
		}
	}
	return result
}

func documents(items []application.Document) []gen.AchievementDocument {
	result := make([]gen.AchievementDocument, len(items))
	for i, doc := range items {
		result[i] = gen.AchievementDocument{ID: gen.DocumentId(doc.ID), Name: doc.Name, Size: doc.Size}
	}
	return result
}

func applicationStory(a application.Application) []gen.ApplicationStoryStep {
	decided := a.Status == application.Approved || a.Status == application.Rejected
	decision := "Итоговое решение"
	switch a.Status {
	case application.Approved:
		decision = "Одобрено"
	case application.Rejected:
		decision = "Отклонено"
	}
	return []gen.ApplicationStoryStep{
		{Date: gen.NewNilDate(a.Date), Label: "Заявка подана", Note: "Заявка зарегистрирована", Done: true},
		{Date: gen.NilDate{Null: true}, Label: "Рассмотрение комиссией", Done: a.Status == application.OnWork || decided},
		{Date: gen.NilDate{Null: true}, Label: decision, Done: decided},
	}
}
