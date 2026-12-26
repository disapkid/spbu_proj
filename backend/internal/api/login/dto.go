package login

import (
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/login"
)

func loginResponse(session usecase.Result) *gen.LoginResponse {
	return &gen.LoginResponse{
		UserId:    session.UserID,
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	}
}
