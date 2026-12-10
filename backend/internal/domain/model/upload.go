package model

import "io"

const (
	MaxDocumentSize  = 10 << 20
	MaxDocumentsSize = 25 << 20
)

type Upload struct {
	Name, ContentType string
	Size              int64
	Body              io.Reader
}
