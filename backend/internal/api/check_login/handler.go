package check_login

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	gen "spbu_proj/internal/generated"
)

type CheckLoginHandler struct {
	checkLogin func(context.Context, string) error
}

func New(checkLogin func(context.Context, string) error) CheckLoginHandler {
	return CheckLoginHandler{checkLogin: checkLogin}
}

func (h CheckLoginHandler) CheckLogin(ctx context.Context, params gen.CheckLoginParams) (gen.CheckLoginRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	login, err := request.NormalizeLogin(string(params.Login))
	if err != nil {
		return nil, err
	}
	if err := h.checkLogin(ctx, login); err != nil {
		return nil, err
	}
	return &gen.CheckLoginNoContent{}, nil
}
