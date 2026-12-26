package api_test

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"spbu_proj/internal/api/internal/apitest"
)

func TestUUIDMigrationPreservesUserReferences(t *testing.T) {
	_, db, _ := apitest.NewServer(t, "../../migrations")
	apitest.ExecSQL(t, db, `INSERT INTO applications (id, user_id, reviewer_id, status, submitted_at)
		VALUES (1, 'alice', 'admin', 'on_work', CURRENT_TIMESTAMP)`)
	apitest.ExecSQL(t, db, `INSERT INTO avatars (user_id, object_key, original_name, size_bytes, content_type)
		VALUES ('alice', 'avatars/test', 'photo.jpg', 10, 'image/jpeg')`)
	stableID := uuid.NewString()
	apitest.ExecSQL(t, db, `INSERT INTO users (id, login) VALUES (?, 'existing-uuid')`, stableID)
	sql, err := os.ReadFile("../../migrations/20261211110000_user_ids_uuid.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(sql), "-- +goose Down")
	apitest.ExecSQL(t, db, "BEGIN;"+up+"COMMIT;")
	var owner, reviewer string
	err = db.QueryRow(`SELECT u.id, r.id FROM applications a
		JOIN users u ON u.id = a.user_id JOIN users r ON r.id = a.reviewer_id
		JOIN user_data p ON p.user_id = u.id JOIN avatars v ON v.user_id = p.user_id
		WHERE a.id = 1 AND u.login = 'alice' AND r.login = 'admin' AND u.auth_token_hash IS NULL`).Scan(&owner, &reviewer)
	if err != nil || owner == reviewer || uuid.Validate(owner) != nil || uuid.Validate(reviewer) != nil {
		t.Fatalf("invalid migrated references: %q, %q, %v", owner, reviewer, err)
	}
	var id string
	if err := db.QueryRow("SELECT id FROM users WHERE login = 'existing-uuid'").Scan(&id); err != nil || id != stableID {
		t.Fatalf("existing UUID changed: %q, %v", id, err)
	}
}
