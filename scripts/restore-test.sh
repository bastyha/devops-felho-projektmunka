#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ] || [ ! -s "$1" ]; then
  echo "usage: scripts/restore-test.sh <non-empty-backup.dump>" >&2
  exit 2
fi

backup=$(realpath "$1")
container="gardener-restore-test-$$"
cleanup() {
  docker rm --force "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

docker run --detach --rm \
  --name "$container" \
  --env POSTGRES_USER=szent \
  --env POSTGRES_PASSWORD=restore-test-only \
  --env POSTGRES_DB=gardener \
  postgres:16.13-alpine >/dev/null

ready=0
attempt=0
while [ "$attempt" -lt 30 ]; do
  if docker exec "$container" pg_isready -U szent -d gardener >/dev/null 2>&1; then
    ready=1
    break
  fi
  attempt=$((attempt + 1))
  sleep 2
done
if [ "$ready" -ne 1 ]; then
  echo "temporary PostgreSQL did not become ready" >&2
  exit 1
fi

cat "$backup" | docker exec --interactive "$container" pg_restore \
  --exit-on-error --no-owner --no-acl \
  --username szent --dbname gardener
user_count=$(docker exec "$container" psql --username szent --dbname gardener --tuples-only --no-align \
  --command "SELECT count(*) FROM users")
post_count=$(docker exec "$container" psql --username szent --dbname gardener --tuples-only --no-align \
  --command "SELECT count(*) FROM posts")
if ! [[ "$user_count" =~ ^[0-9]+$ ]] || [ "$user_count" -eq 0 ] ||
  ! [[ "$post_count" =~ ^[0-9]+$ ]] || [ "$post_count" -eq 0 ]; then
  echo "restored data is incomplete: users=$user_count posts=$post_count" >&2
  exit 1
fi
printf 'Restore validation passed: users=%s posts=%s\n' "$user_count" "$post_count"
