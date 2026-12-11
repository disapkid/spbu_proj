-- +goose NO TRANSACTION
-- +goose Up
-- +goose StatementBegin
PRAGMA foreign_keys = OFF;
BEGIN TRANSACTION;

CREATE TABLE applications_new (
    id INTEGER PRIMARY KEY CHECK (id > 0),
    user_id TEXT NOT NULL REFERENCES users(id),
    reviewer_id TEXT REFERENCES users(id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'on_work', 'approved', 'rejected'))
) STRICT;

INSERT INTO applications_new (id, user_id, reviewer_id, title, description, created_at, status)
SELECT id, user_id, reviewer_id, title, description, created_at, status
FROM applications;

DROP TABLE applications;
ALTER TABLE applications_new RENAME TO applications;

CREATE INDEX applications_user_id_idx ON applications (user_id);
CREATE INDEX applications_reviewer_id_idx ON applications (reviewer_id);

COMMIT;
PRAGMA foreign_keys = ON;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
PRAGMA foreign_keys = OFF;
BEGIN TRANSACTION;

CREATE TABLE applications_old (
    id INTEGER PRIMARY KEY CHECK (id > 0),
    user_id TEXT NOT NULL REFERENCES users(id),
    reviewer_id TEXT REFERENCES users(id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'on_work', 'approved'))
) STRICT;

INSERT INTO applications_old (id, user_id, reviewer_id, title, description, created_at, status)
SELECT id, user_id, reviewer_id, title, description, created_at, status
FROM applications;

DROP TABLE applications;
ALTER TABLE applications_old RENAME TO applications;

CREATE INDEX applications_user_id_idx ON applications (user_id);
CREATE INDEX applications_reviewer_id_idx ON applications (reviewer_id);

COMMIT;
PRAGMA foreign_keys = ON;
-- +goose StatementEnd
