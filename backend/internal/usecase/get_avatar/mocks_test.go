package get_avatar

import (
	"context"

	"spbu_proj/internal/domain/user"
)

type cancelingRepository struct {
	cancel context.CancelFunc
}

func (r cancelingRepository) Avatar(_ context.Context, _ string) (*user.Avatar, error) {
	r.cancel()
	return &user.Avatar{Key: "avatar"}, nil
}
