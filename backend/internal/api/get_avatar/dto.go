package get_avatar

import (
	"fmt"
	"io"

	gen "spbu_proj/internal/generated"
)

func avatarResponse(body io.Reader, contentType string) (gen.GetAvatarRes, error) {
	switch contentType {
	case "image/png":
		return &gen.GetAvatarOKImagePNG{Data: body}, nil
	case "image/jpeg":
		return &gen.GetAvatarOKImageJpeg{Data: body}, nil
	default:
		return nil, fmt.Errorf("unexpected stored avatar type %q", contentType)
	}
}
