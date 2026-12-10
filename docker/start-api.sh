#!/bin/sh
set -eu

goose -dir /app/migrations sqlite3 "$APP_SQLITE_PATH" up

if [ -n "${APP_DEMO_PASSWORD_HASH:-}" ]; then
    # Restrict the alphabet before interpolating this bcrypt hash into SQL.
    case "$APP_DEMO_PASSWORD_HASH" in
        *[!a-zA-Z0-9./\$]*)
            echo "APP_DEMO_PASSWORD_HASH must be a bcrypt hash" >&2
            exit 1
            ;;
    esac
    if ! printf '%s\n' "$APP_DEMO_PASSWORD_HASH" | grep -Eq '^\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]{53}$'; then
        echo "APP_DEMO_PASSWORD_HASH must be a bcrypt hash" >&2
        exit 1
    fi

    sqlite3 -bail "$APP_SQLITE_PATH" <<SQL
PRAGMA foreign_keys = ON;
BEGIN;
INSERT INTO users (id, login, password_hash) VALUES ('local-demo', 'local-demo', '$APP_DEMO_PASSWORD_HASH')
ON CONFLICT(id) DO UPDATE SET password_hash = excluded.password_hash,
    auth_token_hash = NULL, auth_token_expires_at = NULL
WHERE users.password_hash IS NOT excluded.password_hash;
INSERT INTO user_data (user_id, name, surname, role, department, email, term)
VALUES ('local-demo', 'Демо', 'Пользователь', 'Преподаватель', 'Демо-кафедра', 'demo@example.org', 'Демо')
ON CONFLICT(user_id) DO NOTHING;
COMMIT;
SQL
fi

exec /usr/local/bin/spbu-api
