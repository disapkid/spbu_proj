-- +goose Up

CREATE TABLE users (
    id TEXT NOT NULL PRIMARY KEY CHECK (length(trim(id)) > 0),
    login TEXT NOT NULL UNIQUE CHECK (length(trim(login)) > 0),
    -- Accounts provisioned for Bearer authentication have no password.
    password_hash TEXT CHECK (length(trim(password_hash)) > 0)
) STRICT;

CREATE TABLE user_data (
    user_id TEXT NOT NULL PRIMARY KEY REFERENCES users(id),
    name TEXT NOT NULL,
    surname TEXT NOT NULL,
    role TEXT NOT NULL,
    department TEXT NOT NULL,
    email TEXT NOT NULL,
    term TEXT NOT NULL
) STRICT;

CREATE TABLE applications (
    id INTEGER PRIMARY KEY CHECK (id > 0),
    user_id TEXT NOT NULL REFERENCES users(id),
    reviewer_id TEXT REFERENCES users(id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'on_work', 'approved'))
) STRICT;

CREATE TABLE application_documents (
    id INTEGER PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id),
    object_key TEXT NOT NULL UNIQUE CHECK (length(object_key) > 0),
    original_name TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes >= 0),
    content_type TEXT NOT NULL CHECK (content_type IN ('application/pdf', 'image/png', 'image/jpeg'))
) STRICT;

CREATE TABLE avatars (
    user_id TEXT NOT NULL PRIMARY KEY REFERENCES users(id),
    object_key TEXT NOT NULL UNIQUE CHECK (length(object_key) > 0),
    original_name TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
    content_type TEXT NOT NULL CHECK (content_type IN ('image/png', 'image/jpeg')),
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
) STRICT;

CREATE INDEX applications_user_id_idx ON applications (user_id);
CREATE INDEX applications_reviewer_id_idx ON applications (reviewer_id);
CREATE INDEX application_documents_application_id_idx ON application_documents (application_id);

-- +goose Down

DROP TABLE avatars;
DROP TABLE application_documents;
DROP TABLE applications;
DROP TABLE user_data;
DROP TABLE users;
