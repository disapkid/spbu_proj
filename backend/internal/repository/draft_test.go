package repository

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"spbu_proj/internal/domain/application"
	domainerrors "spbu_proj/internal/domain/errors"
)

func newDraftRepository(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	repo, err := OpenSQLite(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(sql), "-- +goose Down")
		if _, err := repo.db.ExecContext(t.Context(), up); err != nil {
			t.Fatal(path, err)
		}
	}

	const seed = `
		INSERT INTO users (id, login) VALUES ('alice','alice'),('bob','bob'),('admin','admin');
		INSERT INTO user_data (user_id,name,surname,role,department,email,term)
		SELECT id,'','',CASE WHEN id='admin' THEN 'admin' ELSE '' END,'','','' FROM users;`
	if _, err := repo.db.ExecContext(t.Context(), seed); err != nil {
		t.Fatal(err)
	}
	return repo
}

func evidence(key string) application.Document {
	return application.Document{Key: key, Name: key + ".pdf", Size: 100, ContentType: "application/pdf"}
}

func TestSaveDraftRollbackAndDiscard(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	original, _, err := repo.SaveDraft(ctx, "alice", application.Draft{Achievements: []application.Achievement{
		{Documents: []application.Document{evidence("first"), evidence("second")}},
	}})
	if err != nil || original.Revision == "" || len(original.Achievements) != 1 || len(original.Achievements[0].Documents) != 2 {
		t.Fatalf("create draft: %+v, %v", original, err)
	}
	first, second := original.Achievements[0].Documents[0], original.Achievements[0].Documents[1]
	if first.ID <= 0 || second.ID <= first.ID {
		t.Fatalf("unexpected IDs: %d and %d", first.ID, second.ID)
	}
	if _, keys, err := repo.SaveDraft(ctx, "alice", application.Draft{}); !errors.Is(err, domainerrors.ErrDraftConflict) || len(keys) != 0 {
		t.Fatalf("blind overwrite: keys %v, err %v", keys, err)
	}
	if keys, err := repo.DiscardDraft(ctx, "alice", "stale"); !errors.Is(err, domainerrors.ErrDraftConflict) || len(keys) != 0 {
		t.Fatalf("stale discard: keys %v, err %v", keys, err)
	}
	if _, _, err := repo.SaveDraft(ctx, "bob", application.Draft{Achievements: original.Achievements}); !errors.Is(err, domainerrors.ErrInvalidDraftDocument) {
		t.Fatalf("retain foreign document: %v", err)
	}
	invalid := application.Draft{Revision: original.Revision, Achievements: []application.Achievement{
		{Documents: []application.Document{first, evidence("conflict"), evidence("conflict")}},
	}}
	if _, keys, err := repo.SaveDraft(ctx, "alice", invalid); err == nil || len(keys) != 0 {
		t.Fatalf("duplicate object key: keys %v, err %v", keys, err)
	}
	if got, err := repo.LoadDraft(ctx, "alice"); err != nil || !reflect.DeepEqual(got, original) {
		t.Fatalf("draft after failed writes: %+v, %v", got, err)
	}

	replacement := application.Draft{Revision: original.Revision, Achievements: []application.Achievement{
		{Documents: []application.Document{evidence("third"), {ID: first.ID}}},
	}}
	saved, keys, err := repo.SaveDraft(ctx, "alice", replacement)
	if err != nil || saved.Revision == original.Revision || !slices.Equal(keys, []string{"second"}) {
		t.Fatalf("replace: %+v, keys %v, err %v", saved, keys, err)
	}
	docs := saved.Achievements[0].Documents
	if len(docs) != 2 || docs[0].ID <= second.ID || docs[1] != first {
		t.Fatalf("new and retained documents: %+v", docs)
	}
	keys, err = repo.DiscardDraft(ctx, "alice", saved.Revision)
	slices.Sort(keys)
	if err != nil || !slices.Equal(keys, []string{"first", "third"}) {
		t.Fatalf("discard: keys %v, err %v", keys, err)
	}
	if _, err := repo.AchievementDocument(ctx, "alice", first.ID); !errors.Is(err, domainerrors.ErrDocumentNotFound) {
		t.Fatalf("discarded document: %v", err)
	}
	if _, _, err := repo.SaveDraft(ctx, "alice", saved); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("stale update after discard: %v", err)
	}
}

func TestConcurrentSaveDraft(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	saved, _, err := repo.SaveDraft(ctx, "alice", application.Draft{})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, description := range []string{"one", "two"} {
		go func() {
			<-start
			draft := application.Draft{Revision: saved.Revision, Achievements: []application.Achievement{{Description: description}}}
			_, _, err := repo.SaveDraft(ctx, "alice", draft)
			results <- err
		}()
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, domainerrors.ErrDraftConflict) {
		t.Fatalf("expected one success and one conflict, got %v and %v", first, second)
	}
}

func TestSubmitDraft(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	draft := application.Draft{Achievements: []application.Achievement{
		{CategoryCode: "10051", Description: "Лекция", Links: []string{"123", "https://example.org"},
			Documents: []application.Document{evidence("one"), evidence("two")}},
		{CategoryCode: "1005", Description: "Работа", Links: []string{"1-2.3"}},
	}}
	saved, _, err := repo.SaveDraft(ctx, "alice", draft)
	if err != nil {
		t.Fatal(err)
	}
	var applicationID, achievementID int64
	const draftIDs = `SELECT a.id, h.id FROM applications a JOIN achievements h ON h.application_id = a.id
		WHERE a.user_id = 'alice' AND a.status = 'draft' AND a.submitted_at IS NULL AND h.position = 0`
	if err := repo.db.QueryRowContext(ctx, draftIDs).Scan(&applicationID, &achievementID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, "UPDATE applications SET created_at = '2001-01-01 00:00:00' WHERE id = ?", applicationID); err != nil {
		t.Fatal(err)
	}
	docID := saved.Achievements[0].Documents[0].ID
	if _, err := repo.AchievementDocument(ctx, "admin", docID); !errors.Is(err, domainerrors.ErrDocumentNotFound) {
		t.Fatalf("admin access to private draft: %v", err)
	}
	if _, err := repo.SubmitDraft(ctx, "alice", "stale"); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("stale submission: %v", err)
	}

	const failSubmit = `CREATE TRIGGER fail_submit AFTER UPDATE OF status ON applications BEGIN SELECT RAISE(ABORT,'failed'); END`
	if _, err := repo.db.ExecContext(ctx, failSubmit); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SubmitDraft(ctx, "alice", saved.Revision); err == nil {
		t.Fatal("expected failed submission")
	}
	if got, err := repo.LoadDraft(ctx, "alice"); err != nil || !reflect.DeepEqual(got, saved) {
		t.Fatalf("draft changed on failed submission: %+v, %v", got, err)
	}
	if apps, err := repo.ListAll(ctx, ""); err != nil || len(apps) != 0 {
		t.Fatalf("applications after rollback: %+v, %v", apps, err)
	}
	const resumeSubmit = `DROP TRIGGER fail_submit`
	if _, err := repo.db.ExecContext(ctx, resumeSubmit); err != nil {
		t.Fatal(err)
	}
	submitted, err := repo.SubmitDraft(ctx, "alice", saved.Revision)
	if err != nil || submitted.ID != applicationID || submitted.Status != application.Submitted ||
		submitted.Date.Year() == 2001 || !reflect.DeepEqual(submitted.Achievements, saved.Achievements) {
		t.Fatalf("submitted: %+v, %v", submitted, err)
	}
	var sameAchievement int64
	const submittedIDs = `SELECT h.id FROM applications a JOIN achievements h ON h.application_id = a.id
		WHERE a.id = ? AND a.status = 'submitted' AND a.submitted_at IS NOT NULL AND a.revision IS NULL AND h.position = 0`
	if err := repo.db.QueryRowContext(ctx, submittedIDs, applicationID).Scan(&sameAchievement); err != nil || sameAchievement != achievementID {
		t.Fatalf("achievement after submission: %d, %v", sameAchievement, err)
	}
	if got, err := repo.LoadDraft(ctx, "alice"); err != nil || got.Revision != "" || len(got.Achievements) != 0 {
		t.Fatalf("draft after submission: %+v, %v", got, err)
	}
	if _, err := repo.SubmitDraft(ctx, "alice", saved.Revision); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("repeat submission: %v", err)
	}
	next, _, err := repo.SaveDraft(ctx, "alice", application.Draft{Achievements: []application.Achievement{
		{Documents: []application.Document{evidence("next")}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.SaveDraft(ctx, "alice", saved); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("overwrite new draft with submitted revision: %v", err)
	}
	if _, err := repo.DiscardDraft(ctx, "alice", saved.Revision); !errors.Is(err, domainerrors.ErrDraftConflict) {
		t.Fatalf("discard with submitted revision: %v", err)
	}
	if keys, err := repo.DiscardDraft(ctx, "alice", next.Revision); err != nil || !slices.Equal(keys, []string{"next"}) {
		t.Fatalf("discard next draft: %v %v", keys, err)
	}
	if doc, err := repo.AchievementDocument(ctx, "admin", docID); err != nil || doc.Key != "one" {
		t.Fatalf("admin access to submitted document: %+v, %v", doc, err)
	}
	if _, err := repo.AchievementDocument(ctx, "bob", docID); !errors.Is(err, domainerrors.ErrDocumentNotFound) {
		t.Fatalf("unrelated user access to submitted document: %v", err)
	}
	changed, err := repo.UpdateStatus(ctx, "admin", submitted.ID, application.Approved, submitted.Revision)
	if err != nil || changed.Status != application.Approved || !reflect.DeepEqual(changed.Achievements, saved.Achievements) {
		t.Fatalf("status update: %+v, %v", changed, err)
	}
	if apps, err := repo.List(ctx, "alice", application.Approved); err != nil || len(apps) != 1 || !reflect.DeepEqual(apps[0], changed) {
		t.Fatalf("list: %+v, %v", apps, err)
	}
}

func TestDraftMigrationProtectsExistingApplications(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	migration, err := os.ReadFile("../../migrations/20261226120000_achievement_drafts.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, found := strings.Cut(string(migration), "-- +goose Down")
	if !found {
		t.Fatal("missing rollback")
	}
	draft, _, err := repo.SaveDraft(ctx, "alice", application.Draft{Achievements: []application.Achievement{{Description: "Не удалять"}}})
	if err != nil {
		t.Fatal(err)
	}
	expectRefusal := func(sql, reason string) {
		t.Helper()
		tx, err := repo.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, sql); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected migration to stop at %s, got %v", reason, err)
		}
	}
	expectRefusal(down, "preserve_achievement_applications")
	if got, err := repo.LoadDraft(ctx, "alice"); err != nil || !reflect.DeepEqual(got, draft) {
		t.Fatalf("draft after refused rollback: %+v, %v", got, err)
	}
	if _, err := repo.DiscardDraft(ctx, "alice", draft.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.ExecContext(ctx, down); err != nil {
		t.Fatal(err)
	}
	const oldApplication = `
		INSERT INTO applications (id, user_id, title, description) VALUES (1, 'alice', 'Title', 'Summary');
		INSERT INTO application_documents (application_id, object_key, original_name, size_bytes, content_type)
		VALUES (1, 'stored', 'report.pdf', 100, 'application/pdf')`
	if _, err := repo.db.ExecContext(ctx, oldApplication); err != nil {
		t.Fatal(err)
	}
	expectRefusal(up, "migrate_legacy_applications_first")
	var key string
	const legacyFile = `SELECT d.object_key FROM applications a JOIN application_documents d ON d.application_id = a.id WHERE a.id = 1`
	if err := repo.db.QueryRowContext(ctx, legacyFile).Scan(&key); err != nil || key != "stored" {
		t.Fatalf("document after refused migration: %q, %v", key, err)
	}
}

func TestApplicationWriteRechecksApprovalAndRevision(t *testing.T) {
	repo := newDraftRepository(t)
	ctx := t.Context()
	draft, _, err := repo.SaveDraft(ctx, "alice", application.Draft{
		Title:        "Осень",
		Achievements: []application.Achievement{{CategoryCode: "1005", Description: "Описание", Documents: []application.Document{evidence("original")}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	submitted, err := repo.SubmitDraft(ctx, "alice", draft.Revision)
	if err != nil {
		t.Fatal(err)
	}
	edit := application.Draft{Revision: submitted.Revision, Title: "Другое название", Achievements: submitted.Achievements}
	reject := func(owner string, content application.Draft) {
		t.Helper()
		if _, removed, err := repo.UpdateApplication(ctx, owner, submitted.ID, content); !errors.Is(err, domainerrors.ErrApplicationConflict) || len(removed) != 0 {
			t.Fatalf("unexpected write result: %v, %v", removed, err)
		}
	}
	reject("bob", edit)
	stale := edit
	stale.Revision = "stale"
	reject("alice", stale)
	approved, err := repo.UpdateStatus(ctx, "admin", submitted.ID, application.Approved, submitted.Revision)
	if err != nil {
		t.Fatal(err)
	}
	// The author had already loaded the application when the reviewer approved it.
	reject("alice", edit)
	if got, err := repo.OwnApplication(ctx, "alice", submitted.ID); err != nil || !reflect.DeepEqual(got, approved) {
		t.Fatal("approval did not protect the application")
	}
}
