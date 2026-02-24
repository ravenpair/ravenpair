#!/usr/bin/env bash
set -euo pipefail

# Wrapper around golang-migrate.
# Usage: ./scripts/migrate.sh [up|down|reset|version]
# Requires: migrate (https://github.com/golang-migrate/migrate)

DB_URL="${RAVENPAIR_DATABASE_DSN:-postgres://ravenpair:secret@localhost:5432/ravenpair?sslmode=disable}"
MIGRATIONS_DIR="$(dirname "$0")/../migrations"

CMD="${1:-up}"

case "$CMD" in
  up)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" up
    ;;
  down)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" down 1
    ;;
  reset)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" drop -f
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" up
    ;;
  version)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" version
    ;;
  *)
    echo "Usage: $0 [up|down|reset|version]"
    exit 1
    ;;
esac
