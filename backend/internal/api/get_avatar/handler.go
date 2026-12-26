package get_avatar

import (
	"context"
	"io"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

type GetAvatarHandler struct {
	getAvatar func(context.Context, user.Access) (io.ReadCloser, string, error)
}

func New(getAvatar func(context.Context, user.Access) (io.ReadCloser, string, error)) GetAvatarHandler {
	return GetAvatarHandler{getAvatar: getAvatar}
}

func (h GetAvatarHandler) GetAvatar(ctx context.Context, params gen.GetAvatarParams) (gen.GetAvatarRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, mime, err := h.getAvatar(ctx, request.UserAccess(ctx, params.UserId))
	if err != nil {
		return nil, err
	}
	if body == nil {
		return &gen.GetAvatarNoContent{}, nil
	}
	response, err := avatarResponse(body, mime)
	if err != nil {
		body.Close()
		return nil, err
	}
	return response, nil
}
