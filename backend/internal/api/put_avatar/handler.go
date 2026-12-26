package put_avatar

import (
	"context"

	"spbu_proj/internal/api/internal/request"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

type PutAvatarHandler struct {
	putAvatar func(context.Context, user.Access, file.Upload) error
}

func New(putAvatar func(context.Context, user.Access, file.Upload) error) PutAvatarHandler {
	return PutAvatarHandler{putAvatar: putAvatar}
}

func (h PutAvatarHandler) PutAvatar(ctx context.Context, req *gen.PutAvatarReq, params gen.PutAvatarParams) (gen.PutAvatarRes, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := h.putAvatar(ctx, request.UserAccess(ctx, params.UserId), avatarUpload(req)); err != nil {
		return nil, err
	}
	return &gen.PutAvatarNoContent{}, nil
}
