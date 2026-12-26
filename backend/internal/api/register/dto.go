package register

import (
	"strings"

	"spbu_proj/internal/api/internal/request"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/register"
)

func registrationFields(req *gen.RegisterRequest) (usecase.Fields, error) {
	login, err := request.NormalizeLogin(string(req.Login))
	if err != nil {
		return usecase.Fields{}, err
	}
	return usecase.Fields{
		Login:             login,
		Name:              strings.TrimSpace(req.Name),
		Surname:           strings.TrimSpace(req.Surname),
		NotificationEmail: strings.TrimSpace(string(req.Email)),
	}, nil
}
