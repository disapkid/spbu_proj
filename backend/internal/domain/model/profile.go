package model

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
)

func (r Role) Valid() bool {
	return r == RoleAdmin || r == RoleTeacher
}

type Profile struct {
	ID, Name, Surname, NotificationEmail, Department, Role, Term string
}

func (p Profile) IsAdmin() bool {
	return Role(p.Role) == RoleAdmin
}

func (p Profile) FullName() string {
	return strings.TrimSpace(strings.TrimSpace(p.Name) + " " + strings.TrimSpace(p.Surname))
}

func (p Profile) Initials() string {
	var initials strings.Builder
	for _, part := range []string{p.Name, p.Surname} {
		if name := strings.TrimSpace(part); name != "" {
			letter, _ := utf8.DecodeRuneInString(name)
			initials.WriteRune(unicode.ToUpper(letter))
		}
	}
	return initials.String()
}
