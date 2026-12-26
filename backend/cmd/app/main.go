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
	"spbu_proj/internal/usecase/authenticate"
	checklogin "spbu_proj/internal/usecase/check_login"
	deletedraft "spbu_proj/internal/usecase/delete_application_draft"
	downloadevidence "spbu_proj/internal/usecase/download_achievement_document"
	categories "spbu_proj/internal/usecase/get_achievement_categories"
	getdraft "spbu_proj/internal/usecase/get_application_draft"
	listapplications "spbu_proj/internal/usecase/get_application_list"
	getavatar "spbu_proj/internal/usecase/get_avatar"
	getprofile "spbu_proj/internal/usecase/get_personal_data"
	"spbu_proj/internal/usecase/login"
	patchstatus "spbu_proj/internal/usecase/patch_admin_application_status"
	putapplication "spbu_proj/internal/usecase/put_application"
	putdraft "spbu_proj/internal/usecase/put_application_draft"
	putavatar "spbu_proj/internal/usecase/put_avatar"
	"spbu_proj/internal/usecase/register"
	submitdraft "spbu_proj/internal/usecase/submit_application_draft"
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
		DownloadAchievementDocument: downloadevidence.New(db, objects),
		SubmitApplicationDraft:      submitdraft.New(db),
		DeleteApplicationDraft:      deletedraft.New(db, objects),
		PutApplication:              putapplication.New(db, objects),
		PutApplicationDraft:         putdraft.New(db, objects),
		GetApplicationDraft:         getdraft.New(db),
		GetAchievementCategories:    categories.New(),
		Register:                    register.New(db),
		CheckLogin:                  checklogin.New(db),
		Login:                       login.New(db),
		Authenticate:                authenticate.New(db),
		ListApplications:            listapplications.New(db),
		ReadProfile:                 getprofile.New(db),
		GetAvatar:                   getavatar.New(db, objects),
		PutAvatar:                   putavatar.New(db, objects),
		ChangeApplicationStatus:     patchstatus.New(db),
	})
	if err != nil {
		return fmt.Errorf("initialize HTTP server: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", handler)
	frontend := http.FileServer(http.Dir(envOr("APP_FRONTEND_DIR", "frontend/dist")))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		frontend.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:              envOr("APP_HTTP_ADDR", "127.0.0.1:8080"),
		Handler:           mux,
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
