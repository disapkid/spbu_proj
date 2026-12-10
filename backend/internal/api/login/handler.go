package login

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type LoginHandler struct {
	login func(context.Context, string, string) (model.Session, error)
}

func New(login func(context.Context, string, string) (model.Session, error)) LoginHandler {
	return LoginHandler{login: login}
}

func (h LoginHandler) Login(ctx context.Context, req *gen.LoginRequest) (gen.LoginRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	login, err := request.NormalizeLogin(req.Login)
	if err != nil || req.Password == "" || len(req.Password) > 72 {
		return nil, domainerrors.ErrInvalidRequest
	}
	session, err := h.login(ctx, login, req.Password)
	if err != nil {
		return nil, err
	}
	return dto.Session(session), nil
}
