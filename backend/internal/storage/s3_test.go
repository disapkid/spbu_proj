package storage

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOpenClassifiesS3Errors(t *testing.T) {
	for _, tc := range []struct {
		code    string
		status  int
		missing bool
	}{
		{"NoSuchKey", 404, true},
		{"NoSuchBucket", 404, false},
		{"AccessDenied", 403, false},
		{"InternalError", 500, false},
	} {
		t.Run(tc.code, func(t *testing.T) {
			client, err := minio.New("s3.test:9000", &minio.Options{
				Region: "us-east-1", MaxRetries: 1,
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					return &http.Response{
						Request: r, StatusCode: tc.status,
						Header: http.Header{"Content-Type": {"application/xml"}},
						Body:   io.NopCloser(strings.NewReader("<Error><Code>" + tc.code + "</Code></Error>")),
					}, nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			store := S3{client: client, bucket: "documents"}
			body, err := store.Open(t.Context(), "applications/test")
			if body != nil || err == nil || errors.Is(err, fs.ErrNotExist) != tc.missing {
				t.Fatalf("unexpected open result: body %v, error %v", body, err)
			}
			if !tc.missing && minio.ToErrorResponse(err).Code != tc.code {
				t.Fatalf("expected S3 error %s, got %v", tc.code, err)
			}
		})
	}
}
