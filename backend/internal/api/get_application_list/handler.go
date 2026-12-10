package get_application_list

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type GetApplicationListHandler struct {
	getApplicationList func(context.Context, model.UserAccess, model.Status) ([]model.Application, error)
}

func New(getApplicationList func(context.Context, model.UserAccess, model.Status) ([]model.Application, error)) GetApplicationListHandler {
	return GetApplicationListHandler{getApplicationList: getApplicationList}
}

func (h GetApplicationListHandler) GetApplicationList(ctx context.Context, params gen.GetApplicationListParams) (gen.GetApplicationListRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	applications, err := h.getApplicationList(ctx, request.UserAccess(ctx, params.UserId), dto.ApplicationFilter(params.Filter))
	if err != nil {
		return nil, err
	}
	return dto.ApplicationList(applications), nil
}
