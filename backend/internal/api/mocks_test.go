package api_test

import (
	"io"
	"testing"
)

type unreadableBody struct {
	t *testing.T
}

func (b unreadableBody) Read([]byte) (int, error) {
	b.t.Fatal("request body was read after context cancellation")
	return 0, io.EOF
}
