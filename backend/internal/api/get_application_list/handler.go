package get_application_list

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

type GetApplicationListHandler struct {
	getApplicationList func(context.Context, user.SessionUser, string, application.Status) ([]application.Application, error)
}

func New(getApplicationList func(context.Context, user.SessionUser, string, application.Status) ([]application.Application, error)) GetApplicationListHandler {
	return GetApplicationListHandler{getApplicationList: getApplicationList}
}

func (h GetApplicationListHandler) GetApplicationList(ctx context.Context, params gen.GetApplicationListParams) (gen.GetApplicationListRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	userID, _ := params.UserId.Get()
	actor := request.AuthenticatedUser(ctx)
	applications, err := h.getApplicationList(ctx, actor, userID, applicationFilter(params.Filter))
	if err != nil {
		return nil, err
	}
	return applicationList(applications, actor.Role), nil
}
