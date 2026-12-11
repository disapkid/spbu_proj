package register

import (
	"context"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type RegisterHandler struct {
	register func(context.Context, model.Registration, string) (string, error)
}

func New(register func(context.Context, model.Registration, string) (string, error)) RegisterHandler {
	return RegisterHandler{register: register}
}

func (h RegisterHandler) Register(ctx context.Context, req *gen.RegisterRequest) (gen.RegisterRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	login, err := request.NormalizeLogin(string(req.Login))
	if err != nil {
		return nil, err
	}
	fields := model.Registration{
		Login: login, Name: strings.TrimSpace(req.Name), Surname: strings.TrimSpace(req.Surname),
		NotificationEmail: strings.TrimSpace(string(req.Email)),
	}
	email, err := mail.ParseAddress(fields.NotificationEmail)
	_, domain, _ := strings.Cut(fields.NotificationEmail, "@")
	if !validName(fields.Name) || !validName(fields.Surname) || !strings.Contains(domain, ".") ||
		err != nil || email.Address != fields.NotificationEmail {
		return nil, domainerrors.ErrInvalidRequest
	}

	if !validPassword(req.Password) {
		return nil, domainerrors.ErrInvalidPassword
	}

	userID, err := h.register(ctx, fields, req.Password)
	if err != nil {
		return nil, err
	}
	return &gen.RegisterResponse{UserId: userID}, nil
}

func validName(name string) bool {
	for _, letter := range name {
		if !unicode.IsLetter(letter) || !unicode.In(letter, unicode.Latin, unicode.Cyrillic) {
			return false
		}
	}
	return name != ""
}

func validPassword(value string) bool {
	if utf8.RuneCountInString(value) < 8 {
		return false
	}
	var upper, lower, digit, special bool
	for _, r := range value {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsPunct(r), unicode.IsSymbol(r):
			special = true
		}
	}
	return upper && lower && digit && special
}
