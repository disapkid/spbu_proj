package file

import "io"

type Upload struct {
	Name, ContentType string
	Size              int64
	Body              io.Reader
}
