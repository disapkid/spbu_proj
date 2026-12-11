-- +goose Up
PRAGMA defer_foreign_keys = ON;

CREATE TEMP TABLE user_uuid_map (old_id TEXT PRIMARY KEY, new_id TEXT NOT NULL UNIQUE);
INSERT INTO user_uuid_map (old_id, new_id)
SELECT id, lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
                 substr(hex(randomblob(2)), 2) || '-' || substr('89ab', 1 + (random() & 3), 1) ||
                 substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))
FROM users
WHERE NOT (length(id) = 36 AND substr(id,9,1) = '-' AND substr(id,14,1) = '-'
           AND substr(id,19,1) = '-' AND substr(id,24,1) = '-'
           AND length(replace(id,'-','')) = 32 AND lower(replace(id,'-','')) NOT GLOB '*[^a-f0-9]*');

UPDATE user_data SET user_id = m.new_id FROM user_uuid_map AS m WHERE user_data.user_id = m.old_id;
UPDATE avatars SET user_id = m.new_id FROM user_uuid_map AS m WHERE avatars.user_id = m.old_id;
UPDATE applications SET user_id = m.new_id FROM user_uuid_map AS m WHERE applications.user_id = m.old_id;
UPDATE applications SET reviewer_id = m.new_id FROM user_uuid_map AS m WHERE applications.reviewer_id = m.old_id;
UPDATE users SET id = m.new_id, auth_token_hash = NULL, auth_token_expires_at = NULL
FROM user_uuid_map AS m WHERE users.id = m.old_id;
DROP TABLE user_uuid_map;

-- +goose Down
-- The previous schema accepts UUID strings. Keep assigned IDs and foreign keys stable.
SELECT 1;
