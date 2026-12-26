-- +goose Up
ALTER TABLE applications ADD COLUMN title TEXT NOT NULL DEFAULT '';
ALTER TABLE applications ADD COLUMN content_revision TEXT NOT NULL DEFAULT '';
UPDATE applications SET content_revision = lower(hex(randomblob(16))) WHERE status <> 'draft';

-- +goose Down
CREATE TEMP TABLE require_empty_titles (
    has_titles INTEGER CONSTRAINT preserve_application_titles CHECK (has_titles = 0)
);
INSERT INTO require_empty_titles SELECT EXISTS (SELECT 1 FROM applications WHERE title <> '');
DROP TABLE require_empty_titles;

ALTER TABLE applications DROP COLUMN content_revision;
ALTER TABLE applications DROP COLUMN title;
