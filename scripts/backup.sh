#!/usr/bin/env bash
set -euo pipefail

timestamp=$(date -u +%Y%m%dT%H%M%SZ)
if [ "$#" -gt 1 ]; then
  echo "usage: scripts/backup.sh [output.dump]" >&2
  exit 2
fi
if [ "$#" -eq 1 ]; then
  output=$1
else
  mkdir -p backups
  output="backups/gardener-${timestamp}.dump"
fi

docker compose exec -T db pg_dump \
  --format=custom --no-owner --no-acl \
  --username "${DB_USER:-szent}" --dbname "${DB_NAME:-gardener}" | cat > "$output"
test -s "$output"
printf 'Database backup written to %s\n' "$output"
