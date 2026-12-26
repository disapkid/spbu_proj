package application

const (
	MaxDocumentSize  = 10 << 20
	MaxDocumentsSize = 25 << 20
)

type Document struct {
	ID                     int64
	Key, Name, ContentType string
	Size                   int64
}
