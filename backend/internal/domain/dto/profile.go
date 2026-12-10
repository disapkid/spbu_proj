package dto

import (
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func Profile(profile model.Profile) *gen.FacultyProfile {
	return &gen.FacultyProfile{
		ID: profile.ID, Name: profile.FullName(), Initials: profile.Initials(),
		Email: gen.NotificationEmail(profile.NotificationEmail), Department: profile.Department, Role: profile.Role, Term: profile.Term,
	}
}
