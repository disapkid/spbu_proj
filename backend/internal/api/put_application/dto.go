package put_application

import (
	"spbu_proj/internal/domain/file"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/put_application"
)

func applicationCreate(req *gen.ApplicationCreateMultipart) (usecase.Fields, []file.Upload) {
	uploads := make([]file.Upload, 0, len(req.Documents))
	for _, doc := range req.Documents {
		uploads = append(uploads, file.Upload{Name: doc.Name, Size: doc.Size, Body: doc.File})
	}
	return usecase.Fields{Title: string(req.Title), Summary: string(req.Summary)}, uploads
}
