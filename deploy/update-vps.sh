#!/usr/bin/env bash
# Обновление существующего Отклика без удаления базы и без изменения других проектов.
set -Eeuo pipefail
umask 077
root=/opt/otklik
sha=${1:?Pass a 40-character Git commit SHA}
[[ "$sha" =~ ^[0-9a-f]{40}$ ]]
release="git-$sha"
test -f "$root/.env"
test -L "$root/current"
test -f "$root/current/compose.production.yaml"
test "$(docker inspect -f '{{.State.Running}}' otklik-db-1)" = true
mkdir -p "$root/backups" "$root/releases"
exec 9>"$root/deploy.lock"
flock -n 9
old_source=$(readlink -f "$root/current")
new_source="$root/releases/$release/source"
stamp=$(date -u +%Y%m%dT%H%M%SZ)
old_env="$root/backups/env-before-$release-$stamp"
cp -p "$root/.env" "$old_env"
chmod 600 "$old_env"
export OTK_RELEASE="$release"
# Явно сохраняем действующий внутренний порт.
export OTK_WEB_PORT=8189
compose() { docker compose -p otklik --env-file "$root/.env" -f "$new_source/compose.yaml" -f "$new_source/compose.production.yaml" "$@"; }
# Получаем именно тот коммит, который прошёл проверку, в отдельный каталог.
if [ ! -f "$new_source/compose.production.yaml" ]; then
  temp=$(mktemp -d "$root/releases/.download.XXXXXX")
  trap 'rm -rf "$temp"' EXIT
  curl -fsSL --retry 3 "https://codeload.github.com/anatolyevichdan-glitch/tochka/tar.gz/$sha" -o "$temp/source.tar.gz"
  mkdir "$temp/source"
  tar -xzf "$temp/source.tar.gz" -C "$temp/source" --strip-components=1
  mkdir -p "$(dirname "$new_source")"
  test ! -e "$new_source"
  mv "$temp/source" "$new_source"
  rm -rf "$temp"
  trap - EXIT
fi
compose config --quiet
# Собираем образы, пока старая версия продолжает работать.
docker build -t "otklik-api:$release" "$new_source/backend"
docker build -t "otklik-web:$release" "$new_source"
# Сохраняем и проверяем резервную копию существующей БД.
backup="$root/backups/before-$release-$stamp.dump"
docker exec otklik-db-1 pg_dump -U otklik -d otklik -Fc > "$backup.partial"
test -s "$backup.partial"
docker exec -i otklik-db-1 pg_restore --list < "$backup.partial" >/dev/null
mv "$backup.partial" "$backup"
sha256sum "$backup" > "$backup.sha256"
rollback() {
  code=$?
  trap - ERR
  if [ "$code" -ne 0 ]; then
    echo "Deployment failed; restoring previous application containers." >&2
    cp -p "$old_env" "$root/.env"
    unset OTK_RELEASE OTK_WEB_PORT
    docker compose -p otklik --env-file "$root/.env" -f "$old_source/compose.yaml" -f "$old_source/compose.production.yaml" up -d --no-build --no-deps api web || true
    ln -sfn "$old_source" "$root/current"
  fi
  exit "$code"
}
trap rollback ERR
# Не пересоздаём PostgreSQL; миграции работают с существующим контейнером.
compose run --rm --no-deps migrate
compose up -d --no-build --no-deps api
ready=false
for attempt in $(seq 1 60); do
  if [ "$(docker inspect -f '{{.State.Health.Status}}' otklik-api-1 2>/dev/null || true)" = healthy ]; then ready=true; break; fi
  sleep 2
done
test "$ready" = true
compose up -d --no-build --no-deps web
ready=false
for attempt in $(seq 1 30); do
  if curl -fsS http://127.0.0.1:8189/api/livez >/dev/null && curl -fsS https://otklik.157.228.74.13.sslip.io/api/livez >/dev/null; then ready=true; break; fi
  sleep 2
done
test "$ready" = true
# Фиксируем новый тег только после проверки, остальные секреты не меняются.
python3 - "$root/.env" "$release" <<'PY'
from pathlib import Path
import os, sys
p = Path(sys.argv[1])
lines = p.read_text().splitlines()
lines = [line for line in lines if not line.startswith("OTK_RELEASE=")]
lines.append("OTK_RELEASE=" + sys.argv[2])
tmp = p.with_name(".env.deploy.tmp")
tmp.write_text("\n".join(lines) + "\n")
tmp.chmod(0o600)
os.replace(tmp, p)
PY
ln -sfn "$new_source" "$root/current"
trap - ERR
compose ps
echo "DEPLOYED $sha https://otklik.157.228.74.13.sslip.io/"
