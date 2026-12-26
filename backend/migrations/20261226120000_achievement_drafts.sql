-- +goose Up
-- The old format has no achievement category. Never infer one or discard existing submissions.
CREATE TEMP TABLE require_empty_legacy_applications (
    has_data INTEGER CONSTRAINT migrate_legacy_applications_first CHECK (has_data = 0)
);
INSERT INTO require_empty_legacy_applications
SELECT EXISTS (SELECT 1 FROM applications) OR EXISTS (SELECT 1 FROM application_documents);
DROP TABLE require_empty_legacy_applications;

DROP TABLE application_documents;
DROP TABLE applications;

CREATE TABLE applications (
    id INTEGER PRIMARY KEY AUTOINCREMENT CHECK (id > 0),
    user_id TEXT NOT NULL REFERENCES users(id),
    reviewer_id TEXT REFERENCES users(id),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    submitted_at TEXT,
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'on_work', 'approved', 'rejected')),
    revision TEXT,
    CHECK (
        (status = 'draft' AND revision IS NOT NULL AND length(revision) > 0
            AND submitted_at IS NULL AND reviewer_id IS NULL)
        OR (status <> 'draft' AND revision IS NULL AND submitted_at IS NOT NULL)
    )
) STRICT;

CREATE UNIQUE INDEX applications_one_draft_per_user ON applications (user_id) WHERE status = 'draft';
CREATE INDEX applications_user_id_idx ON applications (user_id);
CREATE INDEX applications_reviewer_id_idx ON applications (reviewer_id);

CREATE TABLE achievements (
    id INTEGER PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 0),
    category_code TEXT NOT NULL,
    description TEXT NOT NULL,
    UNIQUE (application_id, position)
) STRICT;

CREATE TABLE achievement_links (
    achievement_id INTEGER NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 0),
    link TEXT NOT NULL CHECK (length(trim(link)) > 0),
    PRIMARY KEY (achievement_id, position)
) STRICT;

CREATE TABLE achievement_documents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    achievement_id INTEGER NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 0),
    object_key TEXT NOT NULL UNIQUE CHECK (length(object_key) > 0),
    original_name TEXT NOT NULL CHECK (length(trim(original_name)) > 0),
    size_bytes INTEGER NOT NULL CHECK (size_bytes BETWEEN 1 AND 10485760),
    content_type TEXT NOT NULL CHECK (content_type IN (
        'application/pdf', 'image/png', 'image/jpeg', 'application/msword',
        'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
    )),
    UNIQUE (achievement_id, position)
) STRICT;

-- +goose Down
CREATE TEMP TABLE require_empty_applications (
    has_data INTEGER CONSTRAINT preserve_achievement_applications CHECK (has_data = 0)
);
INSERT INTO require_empty_applications SELECT EXISTS (SELECT 1 FROM applications);
DROP TABLE require_empty_applications;

DROP TABLE achievement_documents;
DROP TABLE achievement_links;
DROP TABLE achievements;
DROP TABLE applications;

CREATE TABLE applications (
    id INTEGER PRIMARY KEY CHECK (id > 0),
    user_id TEXT NOT NULL REFERENCES users(id),
    reviewer_id TEXT REFERENCES users(id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'on_work', 'approved', 'rejected'))
) STRICT;

CREATE TABLE application_documents (
    id INTEGER PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id),
    object_key TEXT NOT NULL UNIQUE CHECK (length(object_key) > 0),
    original_name TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes >= 0),
    content_type TEXT NOT NULL CHECK (content_type IN ('application/pdf', 'image/png', 'image/jpeg'))
) STRICT;

CREATE INDEX applications_user_id_idx ON applications (user_id);
CREATE INDEX applications_reviewer_id_idx ON applications (reviewer_id);
CREATE INDEX application_documents_application_id_idx ON application_documents (application_id);
