#!/bin/sh
set -eu

goose -dir /app/migrations sqlite3 "$APP_SQLITE_PATH" up

exec /usr/local/bin/spbu-api
