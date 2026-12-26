package put_application_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"

	"spbu_proj/internal/api/internal/apitest"
	"spbu_proj/internal/api/internal/request"
	putapplication "spbu_proj/internal/api/put_application"
	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/put_application"
)

func TestPutApplicationPassesNormalizedFieldsAndVerifiedUpload(t *testing.T) {
	const document = "%PDF-1.7\n"
	handler := putapplication.New(func(_ context.Context, access user.Access, fields usecase.Fields, uploads []file.Upload) (application.Application, error) {
		if access != (user.Access{AuthenticatedID: "alice", RequestedID: "alice"}) ||
			fields != (usecase.Fields{Title: "Title", Summary: "Summary"}) {
			t.Fatalf("unexpected arguments: %+v, %+v", access, fields)
		}
		if len(uploads) != 1 || uploads[0].Name != "doc.pdf" || uploads[0].ContentType != "application/pdf" {
			t.Fatalf("unexpected uploads: %+v", uploads)
		}
		body, err := io.ReadAll(uploads[0].Body)
		if err != nil || string(body) != document {
			t.Fatal("reading the signature must preserve the upload contents")
		}
		return application.Application{ID: 42, Title: fields.Title, Summary: fields.Summary}, nil
	})
	ctx := request.WithAuthenticatedUser(t.Context(), user.SessionUser{ID: "alice"})
	res, err := handler.PutApplication(ctx, &gen.ApplicationCreateMultipart{
		Title: " Title ", Summary: " Summary ",
		Documents: []ht.MultipartFile{{
			Name: "doc.pdf", Size: int64(len(document)), File: strings.NewReader(document),
		}},
	}, gen.PutApplicationParams{UserId: "alice"})

	result, ok := res.(*gen.Application)
	if err != nil || !ok || result.ID != 42 || result.Title != "Title" {
		t.Fatalf("unexpected result: %v, %v", res, err)
	}
}

func TestPutApplicationRejectsInvalidInput(t *testing.T) {
	handler := putapplication.New(func(context.Context, user.Access, usecase.Fields, []file.Upload) (application.Application, error) {
		t.Fatal("invalid request reached the use case")
		return application.Application{}, nil
	})
	const invalidPDF = "plain text"
	for _, tc := range []struct {
		name string
		body gen.ApplicationCreateMultipart
		want error
	}{
		{"empty title", gen.ApplicationCreateMultipart{Title: " ", Summary: "Summary"}, domainerrors.ErrEmptyTitle},
		{"oversized upload", gen.ApplicationCreateMultipart{Title: "Title", Summary: "Summary",
			Documents: []ht.MultipartFile{{Name: "doc.pdf", Size: application.MaxDocumentSize + 1}}}, domainerrors.ErrInvalidDocumentSize},
		{"invalid signature", gen.ApplicationCreateMultipart{Title: "Title", Summary: "Summary",
			Documents: []ht.MultipartFile{{Name: "doc.pdf", Size: int64(len(invalidPDF)), File: strings.NewReader(invalidPDF)}}},
			domainerrors.ErrInvalidDocumentType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := handler.PutApplication(t.Context(), &tc.body, gen.PutApplicationParams{UserId: "alice"})
			if res != nil || !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v, %v", tc.want, res, err)
			}
		})
	}
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := putapplication.New(nil).PutApplication(ctx, &gen.ApplicationCreateMultipart{}, gen.PutApplicationParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestPutApplicationStopsValidatingUploadsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := &gen.ApplicationCreateMultipart{
		Title: "Title", Summary: "Summary",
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
	if _, err := putapplication.New(nil).PutApplication(ctx, req, gen.PutApplicationParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestAdminSubmissionRejectedBeforeReadingBody(t *testing.T) {
	server, db, objects := apitest.NewServer(t, "../../../migrations")
	// The existing token must reflect a role change immediately.
	apitest.ExecSQL(t, db, "UPDATE user_data SET role = 'admin' WHERE user_id = 'alice'")
	for _, header := range []string{"", "teacher"} {
		body := readerFunc(func([]byte) (int, error) {
			t.Fatal("request body read for an administrator")
			return 0, io.EOF
		})
		res := apitest.SendWithRole(t, server, "PUT", "/api/v1/applications?userId=alice", "alice-token", header,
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
