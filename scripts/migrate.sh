#!/usr/bin/env bash
set -euo pipefail

ACTION="${1:-up}"
DB_USER="${DB_USER:-root}"
DB_PASSWORD="${DB_PASSWORD:-root}"
DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-3306}"
DB_NAME="${DB_NAME:-app_db}"
MIGRATION_DIR="${MIGRATION_DIR:-db/migrations}"

DSN="mysql://${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST}:${DB_PORT})/${DB_NAME}?multiStatements=true"

case "$ACTION" in
  up)
    migrate -path "$MIGRATION_DIR" -database "$DSN" up
    ;;
  down)
    migrate -path "$MIGRATION_DIR" -database "$DSN" down 1
    ;;
  force)
    VERSION="${2:?version required}"
    migrate -path "$MIGRATION_DIR" -database "$DSN" force "$VERSION"
    ;;
  *)
    echo "usage: ./scripts/migrate.sh [up|down|force version]"
    exit 1
    ;;
esac

