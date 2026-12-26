package get_avatar_test

import "bytes"

type avatarBody struct {
	bytes.Reader
	closed bool
}

func (b *avatarBody) Close() error {
	b.closed = true
	return nil
}
