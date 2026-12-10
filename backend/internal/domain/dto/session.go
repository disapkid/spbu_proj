package dto

import (
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

func Session(session model.Session) *gen.LoginResponse {
	return &gen.LoginResponse{
		UserId:    session.UserID,
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	}
}
