package repository

import (
	"errors"
	"testing"

	"github.com/mattn/go-sqlite3"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

func TestApprovalDuringAuthorWrite(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	draft, _, err := repo.SaveDraft(ctx, "alice", application.Draft{
		Title: "Осень", Achievements: []application.Achievement{
			{CategoryCode: "1005", Description: "Описание", Links: []string{"123"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app, err := repo.SubmitDraft(ctx, "alice", draft.Revision)
	if err != nil {
		t.Fatal(err)
	}

	author, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer author.Rollback()
	if _, err := author.ExecContext(ctx, updateApplicationQuery, "Зима", "v2", app.ID, "alice", app.Revision); err != nil {
		t.Fatal(err)
	}

	// Let the reviewer read the old version. Commit the author's changes only
	// once the second connection starts preparing the status update.
	reviewer, err := repo.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	preparing := make(chan struct{}, 1)
	err = reviewer.Raw(func(conn any) error {
		conn.(*sqlite3.SQLiteConn).RegisterAuthorizer(func(op int, table, column, _ string) int {
			if op == sqlite3.SQLITE_UPDATE && table == "applications" && column == "status" {
				select {
				case preparing <- struct{}{}:
				default:
				}
			}
			return sqlite3.SQLITE_OK
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := reviewer.Close(); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := repo.UpdateStatus(ctx, "admin", app.ID, application.Approved, app.Revision)
		done <- err
	}()
	select {
	case <-preparing:
	case err := <-done:
		t.Fatalf("approval returned before the author committed: %v", err)
	}
	if err := author.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, domainerrors.ErrApplicationConflict) {
		t.Fatalf("expected a version conflict, got %v", err)
	}
	got, err := repo.OwnApplication(ctx, "alice", app.ID)
	if err != nil || got.Revision != "v2" || got.Status != application.Submitted {
		t.Fatal("the new version must remain unapproved")
	}
}
