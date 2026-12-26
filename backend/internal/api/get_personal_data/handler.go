package get_personal_data

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

type GetPersonalDataHandler struct {
	getPersonalData func(context.Context, user.Access) (user.Profile, error)
}

func New(getPersonalData func(context.Context, user.Access) (user.Profile, error)) GetPersonalDataHandler {
	return GetPersonalDataHandler{getPersonalData: getPersonalData}
}

func (h GetPersonalDataHandler) GetPersonalData(ctx context.Context, params gen.GetPersonalDataParams) (gen.GetPersonalDataRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	profile, err := h.getPersonalData(ctx, request.UserAccess(ctx, params.UserId))
	if err != nil {
		return nil, err
	}
	return profileResponse(profile), nil
}
