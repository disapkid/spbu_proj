package put_avatar

import (
	"spbu_proj/internal/domain/file"
	gen "spbu_proj/internal/generated"
)

func avatarUpload(req *gen.PutAvatarReq) file.Upload {
	avatar := req.Avatar
	return file.Upload{Name: avatar.Name, Size: avatar.Size, Body: avatar.File}
}
