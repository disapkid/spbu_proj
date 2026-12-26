package request

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"path"
	"strings"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
)

func validateDocumentSizes(uploads []file.Upload) error {
	var total int64
	for _, upload := range uploads {
		if strings.TrimSpace(upload.Name) == "" {
			return domainerrors.ErrEmptyDocumentName
		}
		if upload.Size <= 0 || upload.Size > application.MaxDocumentSize {
			return domainerrors.ErrInvalidDocumentSize
		}
		total += upload.Size
		if total > application.MaxDocumentsSize {
			return domainerrors.ErrInvalidDocumentsSize
		}
	}
	return nil
}

func validateEvidence(ctx context.Context, upload *file.Upload) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ext := strings.ToLower(path.Ext(upload.Name))
	if ext == ".doc" || ext == ".docx" {
		return validateWord(ctx, upload, ext)
	}
	header := make([]byte, min(int64(8), upload.Size))
	_, readErr := io.ReadFull(upload.Body, header)
	if err := ctx.Err(); err != nil {
		return err
	}
	if readErr != nil {
		return domainerrors.ErrInvalidRequest
	}
	switch {
	case ext == ".pdf" && bytes.HasPrefix(header, []byte("%PDF-")):
		upload.ContentType = "application/pdf"
	case ext == ".png" && bytes.HasPrefix(header, []byte("\x89PNG\r\n\x1a\n")):
		upload.ContentType = "image/png"
	case (ext == ".jpeg" || ext == ".jpg") && bytes.HasPrefix(header, []byte("\xff\xd8\xff")):
		upload.ContentType = "image/jpeg"
	default:
		return domainerrors.ErrInvalidEvidenceType
	}
	upload.Body = io.MultiReader(bytes.NewReader(header), upload.Body)
	return nil
}

func validateWord(ctx context.Context, upload *file.Upload, ext string) error {
	// Word files need inspection beyond the header. Size was checked before reading.
	data := make([]byte, upload.Size)
	_, readErr := io.ReadFull(upload.Body, data)
	if err := ctx.Err(); err != nil {
		return err
	}
	if readErr != nil {
		return domainerrors.ErrInvalidRequest
	}
	switch {
	case ext == ".doc" && len(data) > 512 && bytes.HasPrefix(data, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")) &&
		bytes.Contains(data[512:], []byte("W\x00o\x00r\x00d\x00D\x00o\x00c\x00u\x00m\x00e\x00n\x00t\x00\x00\x00")):
		upload.ContentType = "application/msword"
	case ext == ".docx" && isDOCX(data):
		upload.ContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return domainerrors.ErrInvalidEvidenceType
	}
	upload.Body = bytes.NewReader(data)
	return nil
}

func isDOCX(data []byte) bool {
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return false
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	var document, contentTypes *zip.File
	for _, part := range archive.File {
		switch part.Name {
		case "word/document.xml":
			document = part
		case "[Content_Types].xml":
			contentTypes = part
		case "word/vbaProject.bin":
			return false
		}
	}
	return hasXMLRoot(contentTypes, "Types") && hasXMLRoot(document, "document")
}

// Inspect only the beginning of each required part, even for highly compressed files.
func hasXMLRoot(part *zip.File, name string) bool {
	if part == nil {
		return false
	}
	body, err := part.Open()
	if err != nil {
		return false
	}
	defer body.Close()
	decoder := xml.NewDecoder(io.LimitReader(body, 64<<10))
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		if root, ok := token.(xml.StartElement); ok {
			return root.Name.Local == name
		}
	}
}
