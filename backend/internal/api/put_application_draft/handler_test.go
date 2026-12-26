package put_application_draft_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"

	"spbu_proj/internal/api/internal/apitest"
	handler "spbu_proj/internal/api/put_application_draft"
	domainerrors "spbu_proj/internal/domain/errors"
	gen "spbu_proj/internal/generated"
)

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result, err := handler.New(nil).PutApplicationDraft(ctx, nil); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation before processing, got %v, %v", result, err)
	}
}

func TestUpdateDraftPreservesRetainedDocumentsAndRejectsStaleRevision(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	original := apitest.DraftWithDocument(t, server)
	id := original.Achievements[0].Documents[0].ID
	const fields = `{"revision":"%s","achievements":[
        {"categoryCode":"1005","description":"","links":[" https://example.org/a?a=1&b=2 ","","0.-"],"documentIds":[%d],"fileCount":1},
        {"categoryCode":"","description":"Заполню позже","links":[],"documentIds":[],"fileCount":1}]}`
	jpg := apitest.Evidence{Name: "image.JpEg", Body: "\xff\xd8\xffjpeg"}
	png := apitest.Evidence{Name: "image.png", Body: "\x89PNG\r\n\x1a\nrest"}
	apitest.PutDraft(t, server, "bob-token", fmt.Sprintf(fields, "", id), 400, jpg, png)
	payload := fmt.Sprintf(fields, original.Revision, id)
	res := apitest.PutDraft(t, server, "alice-token", payload, 200, jpg, png)
	if strings.Contains(res.Body.String(), "achievements/") {
		t.Fatal("internal object key leaked")
	}
	saved := apitest.Decode[gen.ApplicationDraft](t, res)
	if saved.Revision == original.Revision || len(saved.Achievements) != 2 || len(objects) != 3 {
		t.Fatal("incomplete draft update")
	}
	a, b := saved.Achievements[0], saved.Achievements[1]
	if len(a.Documents) != 2 || a.Documents[0].ID != id || a.Documents[1].Name != jpg.Name || len(b.Documents) != 1 || b.Documents[0].Name != png.Name ||
		len(a.Links) != 2 || a.Links[0] != "https://example.org/a?a=1&b=2" || a.Links[1] != "0.-" || b.Description != "Заполню позже" {
		t.Fatalf("incorrect evidence grouping: %+v", saved)
	}
	apitest.PutDraft(t, server, "alice-token", payload, 409, jpg, png)
	if len(objects) != 3 {
		t.Fatal("stale update changed objects")
	}
	remove := fmt.Sprintf(`{"revision":"%s","achievements":[{"categoryCode":"1005","description":"","links":[],"documentIds":[%d],"fileCount":0}]}`, saved.Revision, id)
	apitest.PutDraft(t, server, "alice-token", remove, 200)
	if len(objects) != 1 {
		t.Fatal("orphaned documents in storage")
	}
	apitest.Send(t, server, "GET", fmt.Sprintf("/api/v1/achievement-documents/%d", id), "alice-token", "", nil, 200)
}

func TestInternationalEvidenceHost(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const payload = `{"revision":"","achievements":[{"categoryCode":"10051","description":"Занятие","links":[%q],"documentIds":[],"fileCount":0}]}`
	for _, host := range []string{"%FF.example", "%C2%A0.example", "\u200b"} {
		apitest.PutDraft(t, server, "alice-token", fmt.Sprintf(payload, "https://"+host+"/"), 400)
	}
	const link = "https://пример.рф/публикация"
	saved := apitest.Decode[gen.ApplicationDraft](t, apitest.PutDraft(t, server, "alice-token", fmt.Sprintf(payload, link), 200))
	if got := saved.Achievements[0].Links[0]; got != link {
		t.Fatalf("unexpected stored link: %q", got)
	}
}

func TestRejectInvalidDraftWithoutUploading(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	const valid = `{"revision":"","achievements":[{"categoryCode":"10051","description":"Text","links":["1-2"],"documentIds":[],"fileCount":1}]}`
	file := apitest.Evidence{Name: "file.pdf", Body: "%PDF-1.7"}
	apitest.PutDraft(t, server, "", valid, 401, file)
	apitest.PutDraft(t, server, "admin-token", "invalid", 409, file)
	apitest.PutDraft(t, server, "alice-token", valid, 400)
	apitest.PutDraft(t, server, "alice-token", `{"revision":"","achievements":[]}`, 400)
	for _, payload := range []string{
		"malformed", valid + "{}", `{"revision":""}`, `{"achievements":[]}`,
		strings.Replace(valid, "10051", "9999", 1),
		strings.Replace(valid, "1-2", "javascript:alert(1)", 1),
		strings.Replace(valid, "1-2", "..-", 1),
		strings.Replace(valid, `"fileCount":1`, `"fileCount":-1`, 1),
		strings.Replace(valid, `"fileCount":1`, `"fileCount":0`, 1),
		strings.Replace(valid, `"fileCount":1`, `"fileCount":9223372036854775807`, 1),
		strings.Replace(valid, `"documentIds":[]`, `"documentIds":[0]`, 1),
		strings.Replace(valid, `"documentIds":[]`, `"documentIds":[123]`, 1),
		strings.Replace(valid, `"documentIds":[]`, `"unknown":[]`, 1),
	} {
		apitest.PutDraft(t, server, "alice-token", payload, 400, file)
	}
	for _, invalid := range []apitest.Evidence{
		{Name: "file.exe", Body: file.Body}, {Name: "file.jpg", Body: file.Body}, {Name: "file.pdf", Body: "plain text"},
		{Name: "empty.pdf"}, {Name: "file.doc", Body: "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1other"},
		{Name: "file.docx", Body: wordArchive(t, "<other/>")}, {Name: "file.docx", Body: "PK\x03\x04"},
	} {
		apitest.PutDraft(t, server, "alice-token", valid, 400, invalid)
	}
	if len(objects) != 0 {
		t.Fatal("invalid request reached object store")
	}
	apitest.Send(t, server, "GET", apitest.DraftPath, "alice-token", "", nil, 204)
}

func wordArchive(t *testing.T, document string) string {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range map[string]string{"[Content_Types].xml": "<Types/>", "word/document.xml": document} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestWordEvidencePreservesBytesAndDetectsTypes(t *testing.T) {
	server, _, objects := apitest.NewServer(t, "../../../migrations")
	const payload = `{"revision":"","achievements":[{"categoryCode":"10051","description":"","links":[],"documentIds":[],"fileCount":2}]}`
	doc := "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" + strings.Repeat("\x00", 504)
	for _, ch := range "WordDocument\x00" {
		doc += string(ch) + "\x00"
	}
	docx := wordArchive(t, `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`)
	apitest.PutDraft(t, server, "alice-token", payload, 200,
		apitest.Evidence{Name: "record.doc", Body: doc}, apitest.Evidence{Name: "record.DOCX", Body: docx})
	want := map[string]string{doc: "application/msword", docx: "application/vnd.openxmlformats-officedocument.wordprocessingml.document"}
	if len(objects) != 2 {
		t.Fatal("missing Word file")
	}
	for _, file := range objects {
		if file.ContentType != want[file.Content] {
			t.Fatalf("unexpected file or content type %s", file.ContentType)
		}
		delete(want, file.Content)
	}
}

func TestPutDraftStopsValidatingUploadsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := &gen.DraftFormMultipart{
		Payload: `{"revision":"","achievements":[{"categoryCode":"1005","description":"","links":[],"documentIds":[],"fileCount":2}]}`,
		Documents: []ht.MultipartFile{
			{
				Name: "first.pdf", Size: 5,
				File: readerFunc(func(p []byte) (int, error) {
					cancel()
					return copy(p, "%PDF-"), nil
				}),
			},
			{
				Name: "second.pdf", Size: 5,
				File: readerFunc(func([]byte) (int, error) {
					t.Fatal("second attachment was read after cancellation")
					return 0, io.EOF
				}),
			},
		},
	}
	if _, err := handler.New(nil).PutApplicationDraft(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestAdminDraftRejectedBeforeReadingBody(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	// The existing token must reflect a role change immediately.
	apitest.ExecSQL(t, db, "UPDATE user_data SET role = 'admin' WHERE user_id = 'alice'")
	for _, header := range []string{"", "teacher"} {
		body := readerFunc(func([]byte) (int, error) {
			t.Fatal("request body read for an administrator")
			return 0, io.EOF
		})
		res := apitest.SendWithRole(t, server, "PUT", apitest.DraftPath, "alice-token", header,
			"multipart/form-data; boundary=test", body, 409)
		if got := apitest.Decode[gen.Error](t, res).Message; got != domainerrors.ErrAdminCannotSubmit.Error() {
			t.Fatalf("unexpected conflict message: %q", got)
		}
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM applications").Scan(&count); err != nil || count != 0 || len(objects) != 0 {
		t.Fatalf("unexpected effects: applications=%d objects=%d err=%v", count, len(objects), err)
	}
}
