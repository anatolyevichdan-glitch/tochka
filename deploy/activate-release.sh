#!/usr/bin/env bash
set -euo pipefail
root=/opt/otklik
release=${1:?Pass a release directory name}
case "$release" in ''|*[!a-zA-Z0-9_-]*) exit 2;; esac
source_dir="$root/releases/$release/source"
test -f "$source_dir/compose.production.yaml"
umask 077
mkdir -p "$root/backups"
if [ ! -f "$root/.env" ]; then
  python3 - <<'PY'
from pathlib import Path
from secrets import token_hex
p = Path('/opt/otklik/.env')
p.write_text('POSTGRES_PASSWORD=' + token_hex(32) + '\nOTK_ESCALATION_KEY=' + token_hex(32) + '\nOTK_WEB_PORT=8189\nOTK_RELEASE=release-20261209a\n')
p.chmod(0o600)
PY
fi
if [ -n "$(docker ps -q --filter 'name=^/otklik-db-1$')" ]; then
  docker exec otklik-db-1 pg_dump -U otklik -d otklik | gzip > "$root/backups/before-$release.sql.gz"
fi
docker load < "$root/releases/$release/images.tar"
cd "$source_dir"
docker compose -p otklik --env-file "$root/.env" -f compose.yaml -f compose.production.yaml config --quiet
docker compose -p otklik --env-file "$root/.env" -f compose.yaml -f compose.production.yaml up --no-build -d
ready=false
for attempt in $(seq 1 30); do
  if curl --fail --silent http://127.0.0.1:8189/api/livez >/dev/null; then ready=true; break; fi
  sleep 2
done
test "$ready" = true
if [ -e "$root/current" ] && [ ! -L "$root/current" ]; then
  echo 'Refusing to replace a non-symlink current path' >&2
  exit 1
fi
ln -sfn "$source_dir" "$root/current"
docker compose -p otklik --env-file "$root/.env" -f compose.yaml -f compose.production.yaml ps
