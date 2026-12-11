#!/usr/bin/env bash
set -euo pipefail
archive=${1:?Pass an Otklik backup archive}
test "$(dirname "$(realpath "$archive")")" = /opt/otklik/backups
[[ $(basename "$archive") =~ ^otklik-[0-9]{8}T[0-9]{6}Z\.dump$ ]]
sha256sum --check "$archive.sha256"
database="otklik_restore_$(date -u +%Y%m%d%H%M%S)"
created=false
cleanup() {
  if [ "$created" = true ]; then
    docker exec otklik-db-1 dropdb -U otklik "$database"
  fi
}
trap cleanup EXIT
docker exec otklik-db-1 createdb -U otklik "$database"
created=true
docker exec -i otklik-db-1 pg_restore -U otklik -d "$database" --no-owner --exit-on-error < "$archive"
count=$(docker exec otklik-db-1 psql -U otklik -d "$database" -At -c 'SELECT count(*) FROM schema_migrations')
test "$count" -ge 7
echo "Restore verified in isolated database: $count migrations"
