package login

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	domainerrors "spbu_proj/internal/domain/errors"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/login"
)

type LoginHandler struct {
	login func(context.Context, string, string) (usecase.Result, error)
}

func New(login func(context.Context, string, string) (usecase.Result, error)) LoginHandler {
	return LoginHandler{login: login}
}

func (h LoginHandler) Login(ctx context.Context, req *gen.LoginRequest) (gen.LoginRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	login, err := request.NormalizeLogin(req.Login)
	if err != nil || req.Password == "" {
		return nil, domainerrors.ErrInvalidRequest
	}
	session, err := h.login(ctx, login, req.Password)
	if err != nil {
		return nil, err
	}
	return loginResponse(session), nil
}
