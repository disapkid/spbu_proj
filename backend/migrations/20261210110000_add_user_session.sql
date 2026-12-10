-- +goose Up

ALTER TABLE users ADD COLUMN auth_token_hash TEXT CHECK (length(auth_token_hash) = 64);
ALTER TABLE users ADD COLUMN auth_token_expires_at INTEGER
    CHECK (
        (auth_token_hash IS NULL AND auth_token_expires_at IS NULL)
        OR (auth_token_hash IS NOT NULL AND auth_token_expires_at IS NOT NULL AND auth_token_expires_at > 0)
    );
CREATE UNIQUE INDEX users_auth_token_hash_idx ON users (auth_token_hash) WHERE auth_token_hash IS NOT NULL;

-- +goose Down

DROP INDEX users_auth_token_hash_idx;
ALTER TABLE users DROP COLUMN auth_token_expires_at;
ALTER TABLE users DROP COLUMN auth_token_hash;
