package response

import (
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func Application(a application.Application) *gen.Application {
	documents := make([]gen.ApplicationDocument, 0, len(a.Documents))
	for _, doc := range a.Documents {
		documents = append(documents, gen.ApplicationDocument{ID: gen.DocumentId(doc.ID), Name: doc.Name, Size: doc.Size})
	}
	return &gen.Application{
		ID:         gen.ApplicationNumber(a.ID),
		Title:      gen.ApplicationTitle(a.Title),
		Summary:    gen.ApplicationSummary(a.Summary),
		Department: a.Department,
		Status:     gen.ApplicationStatus(a.Status),
		Date:       a.Date,
		Story:      applicationStory(a),
		Documents:  documents,
	}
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
