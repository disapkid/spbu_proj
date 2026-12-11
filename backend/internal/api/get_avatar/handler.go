package get_avatar

import (
	"context"
	"fmt"
	"io"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type GetAvatarHandler struct {
	getAvatar func(context.Context, model.UserAccess) (io.ReadCloser, string, error)
}

func New(getAvatar func(context.Context, model.UserAccess) (io.ReadCloser, string, error)) GetAvatarHandler {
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
	switch mime {
	case "image/png":
		return &gen.GetAvatarOKImagePNG{Data: body}, nil
	case "image/jpeg":
		return &gen.GetAvatarOKImageJpeg{Data: body}, nil
	default:
		body.Close()
		return nil, fmt.Errorf("unexpected stored avatar type %q", mime)
	}
}
