package put_application

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/file"
	"spbu_proj/internal/domain/user"
)

func TestPutApplicationRequiresAccessAndProfile(t *testing.T) {
	profileError := errors.New("profile lookup failed")
	for _, tc := range []struct {
		name, authenticatedID, role string
		profileError, want          error
	}{
		{name: "forbidden", authenticatedID: "bob", want: domainerrors.ErrForbidden},
		{name: "admin cannot submit", authenticatedID: "alice", role: string(user.RoleAdmin), want: domainerrors.ErrAdminCannotSubmit},
		{name: "missing profile", authenticatedID: "alice", profileError: domainerrors.ErrProfileNotFound, want: domainerrors.ErrMissingProfile},
		{name: "profile lookup failed", authenticatedID: "alice", profileError: profileError, want: profileError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := testRepository{profile: func(_ context.Context, userID string) (user.Profile, error) {
				if tc.authenticatedID != "alice" || userID != "alice" {
					t.Fatalf("unexpected profile lookup for %q", userID)
				}
				return user.Profile{Role: tc.role}, tc.profileError
			}}
			_, err := New(repo, testObjectStore{}).PutApplication(t.Context(),
				user.Access{AuthenticatedID: tc.authenticatedID, RequestedID: "alice"},
				Fields{}, []file.Upload{{Name: "file.pdf"}})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got error %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPutApplicationSavesUploadsAndCleansUpAfterErrors(t *testing.T) {
	writeError := errors.New("write failed")
	cleanupError := errors.New("cleanup failed")
	for _, tc := range []struct {
		name                                string
		failUpload, failCreate, failCleanup bool
		want                                error
	}{
		{name: "success"},
		{name: "second upload failed", failUpload: true, want: writeError},
		{name: "repository write failed", failCreate: true, want: writeError},
		{name: "cleanup failed", failCreate: true, failCleanup: true, want: cleanupError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			fields := Fields{Title: "Заявка", Summary: "Описание"}
			const body = "%PDF-1.7"
			const contentType = "application/pdf"
			uploads := []file.Upload{
				{Name: "first.pdf", ContentType: contentType, Size: int64(len(body)), Body: strings.NewReader(body)},
				{Name: "second.pdf", ContentType: contentType, Size: int64(len(body)), Body: strings.NewReader(body)},
			}
			var putKeys, deletedKeys []string
			objects := testObjectStore{
				put: func(_ context.Context, key string, reader io.Reader, size int64, mime string) error {
					data, err := io.ReadAll(reader)
					if err != nil || string(data) != body || size != int64(len(body)) || mime != contentType {
						t.Fatalf("unexpected upload metadata or body: size=%d, MIME=%q, err=%v", size, mime, err)
					}
					if !strings.HasPrefix(key, "applications/") || slices.Contains(putKeys, key) {
						t.Fatalf("unexpected object key %q", key)
					}
					putKeys = append(putKeys, key)
					if tc.failUpload && len(putKeys) == 2 {
						return writeError
					}
					return nil
				},
				delete: func(cleanupCtx context.Context, key string) error {
					if err := cleanupCtx.Err(); err != nil {
						t.Fatalf("cleanup inherited cancellation: %v", err)
					}
					deletedKeys = append(deletedKeys, key)
					if tc.failCleanup && len(deletedKeys) == 1 {
						return cleanupError
					}
					return nil
				},
			}
			repo := testRepository{
				profile: func(_ context.Context, userID string) (user.Profile, error) {
					return user.Profile{ID: userID}, nil
				},
				create: func(_ context.Context, userID string, gotFields Fields, documents []application.Document) (application.Application, error) {
					if tc.failUpload || userID != "alice" || gotFields != fields ||
						len(documents) != len(uploads) || len(putKeys) != len(uploads) {
						t.Fatal("repository called with unexpected arguments or before all uploads succeeded")
					}
					for i, doc := range documents {
						want := application.Document{Key: putKeys[i], Name: uploads[i].Name, Size: uploads[i].Size, ContentType: uploads[i].ContentType}
						if doc != want {
							t.Fatalf("document %d: got %+v, want %+v", i, doc, want)
						}
					}
					if tc.failCreate {
						cancel()
						return application.Application{}, writeError
					}
					return application.Application{ID: 42, Title: gotFields.Title, Summary: gotFields.Summary, Documents: documents}, nil
				},
			}

			got, err := New(repo, objects).PutApplication(ctx,
				user.Access{AuthenticatedID: "alice", RequestedID: "alice"}, fields, uploads)
			if !errors.Is(err, tc.want) || len(putKeys) != len(uploads) {
				t.Fatalf("got error %v and %d uploads, want %v and %d uploads", err, len(putKeys), tc.want, len(uploads))
			}
			if tc.want == nil {
				if got.ID != 42 || got.Title != fields.Title || got.Summary != fields.Summary || len(deletedKeys) != 0 {
					t.Fatalf("unexpected application or cleanup: %+v, %v", got, deletedKeys)
				}
			} else if !slices.Equal(deletedKeys, putKeys) {
				t.Fatalf("deleted keys %v, want %v", deletedKeys, putKeys)
			}
		})
	}
}

func TestUseCaseStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	access := user.Access{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil, nil).PutApplication(ctx, access, Fields{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

func TestPutApplicationStopsBetweenOperations(t *testing.T) {
	for _, tc := range []struct {
		name     string
		wantPuts int
	}{
		{name: "after profile"},
		{name: "after first upload", wantPuts: 1},
		{name: "after last upload", wantPuts: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			repo := testRepository{
				profile: func(context.Context, string) (user.Profile, error) {
					if tc.wantPuts == 0 {
						cancel()
					}
					return user.Profile{}, nil
				},
				create: func(context.Context, string, Fields, []application.Document) (application.Application, error) {
					t.Fatal("canceled request attempted to create an application")
					return application.Application{}, nil
				},
			}
			var putKeys, deletedKeys []string
			objects := testObjectStore{
				put: func(_ context.Context, key string, _ io.Reader, _ int64, _ string) error {
					putKeys = append(putKeys, key)
					if len(putKeys) == tc.wantPuts {
						cancel()
					}
					return nil
				},
				delete: func(cleanupCtx context.Context, key string) error {
					if err := cleanupCtx.Err(); err != nil {
						t.Fatalf("cleanup inherited cancellation: %v", err)
					}
					deletedKeys = append(deletedKeys, key)
					return nil
				},
			}
			_, err := New(repo, objects).PutApplication(ctx,
				user.Access{AuthenticatedID: "alice", RequestedID: "alice"}, Fields{}, []file.Upload{
					{Name: "first.pdf", Body: strings.NewReader("%PDF-1.7")},
					{Name: "second.pdf", Body: strings.NewReader("%PDF-1.7")},
				})
			if !errors.Is(err, context.Canceled) || len(putKeys) != tc.wantPuts || !slices.Equal(deletedKeys, putKeys) {
				t.Fatalf("got err=%v, uploads=%v, cleanup=%v; want cancellation and %d uploads cleaned up", err, putKeys, deletedKeys, tc.wantPuts)
			}
		})
	}
}
