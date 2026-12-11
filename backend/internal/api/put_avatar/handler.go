package put_avatar

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/model"
	gen "spbu_proj/internal/generated"
)

type PutAvatarHandler struct {
	putAvatar func(context.Context, model.UserAccess, model.Upload) error
}

func New(putAvatar func(context.Context, model.UserAccess, model.Upload) error) PutAvatarHandler {
	return PutAvatarHandler{putAvatar: putAvatar}
}

func (h PutAvatarHandler) PutAvatar(ctx context.Context, req *gen.PutAvatarReq, params gen.PutAvatarParams) (gen.PutAvatarRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file := req.Avatar
	upload := model.Upload{Name: file.Name, Size: file.Size, Body: file.File}
	if err := h.putAvatar(ctx, request.UserAccess(ctx, params.UserId), upload); err != nil {
		return nil, err
	}
	return &gen.PutAvatarNoContent{}, nil
}
