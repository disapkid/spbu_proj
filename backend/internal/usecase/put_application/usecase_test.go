package put_application

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	domainerrors "spbu_proj/internal/domain/errors"
	"spbu_proj/internal/domain/model"
)

type testRepository struct {
	profile func(context.Context, string) (model.Profile, error)
	create  func(context.Context, string, model.Fields, []model.Document) (model.Application, error)
}

func (r testRepository) Profile(ctx context.Context, userID string) (model.Profile, error) {
	return r.profile(ctx, userID)
}

func (r testRepository) Create(ctx context.Context, userID string, fields model.Fields, documents []model.Document) (model.Application, error) {
	return r.create(ctx, userID, fields, documents)
}

type testObjectStore struct {
	put    func(context.Context, string, io.Reader, int64, string) error
	delete func(context.Context, string) error
}

func (s testObjectStore) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	return s.put(ctx, key, body, size, contentType)
}

func (s testObjectStore) Delete(ctx context.Context, key string) error {
	return s.delete(ctx, key)
}

func TestPutApplicationRequiresAccessAndProfile(t *testing.T) {
	profileError := errors.New("profile lookup failed")
	for _, tc := range []struct {
		name, authenticatedID, role string
		profileError, want          error
	}{
		{name: "forbidden", authenticatedID: "bob", want: domainerrors.ErrForbidden},
		{name: "admin cannot submit", authenticatedID: "alice", role: string(model.RoleAdmin), want: domainerrors.ErrAdminCannotSubmit},
		{name: "missing profile", authenticatedID: "alice", profileError: domainerrors.ErrProfileNotFound, want: domainerrors.ErrMissingProfile},
		{name: "profile lookup failed", authenticatedID: "alice", profileError: profileError, want: profileError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := testRepository{profile: func(_ context.Context, userID string) (model.Profile, error) {
				if tc.authenticatedID != "alice" || userID != "alice" {
					t.Fatalf("unexpected profile lookup for %q", userID)
				}
				return model.Profile{Role: tc.role}, tc.profileError
			}}
			_, err := New(repo, testObjectStore{}).PutApplication(t.Context(),
				model.UserAccess{AuthenticatedID: tc.authenticatedID, RequestedID: "alice"},
				model.Fields{}, []model.Upload{{Name: "file.pdf"}})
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
			fields := model.Fields{Title: "Заявка", Summary: "Описание"}
			const body = "%PDF-1.7"
			const contentType = "application/pdf"
			uploads := []model.Upload{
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
				profile: func(_ context.Context, userID string) (model.Profile, error) {
					return model.Profile{ID: userID}, nil
				},
				create: func(_ context.Context, userID string, gotFields model.Fields, documents []model.Document) (model.Application, error) {
					if tc.failUpload || userID != "alice" || gotFields != fields ||
						len(documents) != len(uploads) || len(putKeys) != len(uploads) {
						t.Fatal("repository called with unexpected arguments or before all uploads succeeded")
					}
					for i, doc := range documents {
						want := model.Document{Key: putKeys[i], Name: uploads[i].Name, Size: uploads[i].Size, ContentType: uploads[i].ContentType}
						if doc != want {
							t.Fatalf("document %d: got %+v, want %+v", i, doc, want)
						}
					}
					if tc.failCreate {
						cancel()
						return model.Application{}, writeError
					}
					return model.Application{ID: 42, Fields: gotFields, Documents: documents}, nil
				},
			}

			got, err := New(repo, objects).PutApplication(ctx,
				model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}, fields, uploads)
			if !errors.Is(err, tc.want) || len(putKeys) != len(uploads) {
				t.Fatalf("got error %v and %d uploads, want %v and %d uploads", err, len(putKeys), tc.want, len(uploads))
			}
			if tc.want == nil {
				if got.ID != 42 || got.Fields != fields || len(deletedKeys) != 0 {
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
	access := model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}
	if _, err := New(nil, nil).PutApplication(ctx, access, model.Fields{}, nil); !errors.Is(err, context.Canceled) {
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
				profile: func(context.Context, string) (model.Profile, error) {
					if tc.wantPuts == 0 {
						cancel()
					}
					return model.Profile{}, nil
				},
				create: func(context.Context, string, model.Fields, []model.Document) (model.Application, error) {
					t.Fatal("canceled request attempted to create an application")
					return model.Application{}, nil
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
				model.UserAccess{AuthenticatedID: "alice", RequestedID: "alice"}, model.Fields{}, []model.Upload{
					{Name: "first.pdf", Body: strings.NewReader("%PDF-1.7")},
					{Name: "second.pdf", Body: strings.NewReader("%PDF-1.7")},
				})
			if !errors.Is(err, context.Canceled) || len(putKeys) != tc.wantPuts || !slices.Equal(deletedKeys, putKeys) {
				t.Fatalf("got err=%v, uploads=%v, cleanup=%v; want cancellation and %d uploads cleaned up", err, putKeys, deletedKeys, tc.wantPuts)
			}
		})
	}
}
