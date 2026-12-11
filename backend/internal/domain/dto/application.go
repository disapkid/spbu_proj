package dto

import (
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func Application(a model.Application) *gen.Application {
	documents := make([]gen.ApplicationDocument, 0, len(a.Documents))
	for _, doc := range a.Documents {
		documents = append(documents, gen.ApplicationDocument{Name: doc.Name, Size: doc.Size})
	}
	steps := a.Story()
	story := make([]gen.ApplicationStoryStep, 0, len(steps))
	for _, step := range steps {
		date := gen.NilDate{Null: true}
		if step.Date != nil {
			date.SetTo(*step.Date)
		}
		story = append(story, gen.ApplicationStoryStep{Date: date, Label: step.Label, Note: step.Note, Done: step.Done})
	}
	return &gen.Application{
		ID:         gen.ApplicationNumber(a.ID),
		Title:      gen.ApplicationTitle(a.Title),
		Summary:    gen.ApplicationSummary(a.Summary),
		Department: a.Department,
		Status:     gen.ApplicationStatus(a.Status),
		Date:       a.Date,
		Story:      story,
		Documents:  documents,
	}
}

func ApplicationList(applications []model.Application) *gen.GetApplicationListOKApplicationJSON {
	response := make(gen.GetApplicationListOKApplicationJSON, 0, len(applications))
	for _, application := range applications {
		response = append(response, *Application(application))
	}
	return &response
}

func ApplicationFilter(filter gen.GetApplicationListFilter) model.Status {
	return model.Status(filter)
}

func UserRole(role gen.UserRole) model.Role {
	return model.Role(role)
}

func ApplicationCreate(req *gen.ApplicationCreateMultipart) (model.Fields, []model.Upload) {
	uploads := make([]model.Upload, 0, len(req.Documents))
	for _, doc := range req.Documents {
		uploads = append(uploads, model.Upload{Name: doc.Name, Size: doc.Size, Body: doc.File})
	}
	return model.Fields{Title: string(req.Title), Summary: string(req.Summary)}, uploads
}

func ApplicationPatch(req *gen.ApplicationPatch, number gen.ApplicationNumber) (int64, model.Changes) {
	var changes model.Changes
	if value, ok := req.Title.Get(); ok {
		title := string(value)
		changes.Title = &title
	}
	if value, ok := req.Summary.Get(); ok {
		summary := string(value)
		changes.Summary = &summary
	}
	return int64(number), changes
}

func ApplicationStatusPatch(req *gen.ApplicationStatusPatch, number gen.ApplicationNumber) (int64, model.Status) {
	return int64(number), model.Status(req.Status)
}
