package request

import (
	"strings"

	domainerrors "spbu_proj/internal/domain/errors"
)

func NormalizeLogin(value string) (string, error) {
	login := strings.TrimSpace(value)
	if login == "" {
		return "", domainerrors.ErrInvalidRequest
	}
	return login, nil
}
