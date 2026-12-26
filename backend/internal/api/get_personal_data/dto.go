package get_personal_data

import (
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

func profileResponse(profile user.Profile) *gen.FacultyProfile {
	return &gen.FacultyProfile{
		ID: profile.ID, Name: profile.FullName(), Initials: profile.Initials(),
		Email: gen.NotificationEmail(profile.NotificationEmail), Department: profile.Department, Role: profile.Role, Term: profile.Term,
	}
}
