package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"spbu_proj/internal/api"
	"spbu_proj/internal/repository"
	"spbu_proj/internal/storage"
	checklogin "spbu_proj/internal/usecase/check_login"
	listapplications "spbu_proj/internal/usecase/get_application_list_required"
	getprofile "spbu_proj/internal/usecase/get_personal_data_request"
	patchapplication "spbu_proj/internal/usecase/patch_application_request"
	putapplication "spbu_proj/internal/usecase/put_application_request"
	"spbu_proj/internal/usecase/register"
	"spbu_proj/internal/usecase/session"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	databasePath, err := filepath.Abs(envOr("APP_SQLITE_PATH", "data/sqlite/app.db"))
	if err != nil {
		return fmt.Errorf("resolve SQLite path: %w", err)
	}
	db, err := repository.OpenSQLite(ctx, databasePath)
	if err != nil {
		return fmt.Errorf("open SQLite: %w", err)
	}
	defer db.Close()

	objects, err := loadObjectStore()
	if err != nil {
		return err
	}
	handler, err := api.NewServer(api.UseCases{
		Register:          register.New(db),
		CheckLogin:        checklogin.New(db),
		Sessions:          session.New(db),
		ListApplications:  listapplications.New(db),
		ReadProfile:       getprofile.New(db),
		CreateApplication: putapplication.New(db, objects),
		EditApplication:   patchapplication.New(db),
	})
	if err != nil {
		return fmt.Errorf("initialize HTTP server: %w", err)
	}

	server := &http.Server{
		Addr:              envOr("APP_HTTP_ADDR", "127.0.0.1:8080"),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.ListenAndServe() }()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func loadObjectStore() (*storage.S3, error) {
	endpoint, err := url.Parse(os.Getenv("S3_ENDPOINT"))
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") ||
		(endpoint.Path != "" && endpoint.Path != "/") || endpoint.User != nil ||
		endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, errors.New("S3_ENDPOINT must be an HTTP(S) URL with a host and no path")
	}
	bucket, accessKey, secretKey := os.Getenv("S3_BUCKET"), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY")
	if bucket == "" || accessKey == "" || secretKey == "" {
		return nil, errors.New("S3_BUCKET, S3_ACCESS_KEY and S3_SECRET_KEY are required")
	}
	return storage.NewS3(endpoint.Host, bucket, os.Getenv("S3_REGION"), accessKey, secretKey, endpoint.Scheme == "https")
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
