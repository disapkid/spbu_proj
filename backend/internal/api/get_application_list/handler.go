package get_application_list

import (
	"context"
	"strings"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/dto"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type GetApplicationListHandler struct {
	getApplicationList func(context.Context, model.UserAccess, model.Role, model.Status) ([]model.Application, error)
}

func New(getApplicationList func(context.Context, model.UserAccess, model.Role, model.Status) ([]model.Application, error)) GetApplicationListHandler {
	return GetApplicationListHandler{getApplicationList: getApplicationList}
}

func (h GetApplicationListHandler) GetApplicationList(ctx context.Context, params gen.GetApplicationListParams) (gen.GetApplicationListRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	role := dto.UserRole(params.XUserRole)
	if !role.Valid() {
		return nil, domainerrors.ErrInvalidParams
	}
	userID, _ := params.UserId.Get()
	if role == model.RoleTeacher && strings.TrimSpace(userID) == "" {
		return nil, domainerrors.ErrInvalidParams
	}
	applications, err := h.getApplicationList(ctx, request.UserAccess(ctx, userID), role, dto.ApplicationFilter(params.Filter))
	if err != nil {
		return nil, err
	}
	return dto.ApplicationList(applications), nil
}
