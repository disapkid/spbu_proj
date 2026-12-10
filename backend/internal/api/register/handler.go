package register

import (
	"context"
	"net/mail"
	"strings"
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
	if fields.Name == "" || fields.Surname == "" ||
		utf8.RuneCountInString(req.Password) < 8 || len(req.Password) > 72 ||
		err != nil || email.Address != fields.NotificationEmail {
		return nil, domainerrors.ErrInvalidRequest
	}

	userID, err := h.register(ctx, fields, req.Password)
	if err != nil {
		return nil, err
	}
	return &gen.RegisterResponse{UserId: userID}, nil
}
