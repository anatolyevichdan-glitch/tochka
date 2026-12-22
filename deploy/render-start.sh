#!/bin/sh
set -eu
# Ключ шифрования и пароль сотрудников создаются платформой, а не хранятся в Git.
: "${OTK_RENDER_SECRET:?Missing encryption secret}"
: "${OTK_DATABASE_URL:?Missing PostgreSQL URL}"
: "${OTK_BOOTSTRAP_PASSWORD:?Missing initial staff password}"
export OTK_ESCALATION_KEY="$(printf '%s' "$OTK_RENDER_SECRET" | sha256sum | cut -d ' ' -f1)"
export OTK_HTTP_ADDR="0.0.0.0:${PORT:-10000}"
# Сначала подготавливаем PostgreSQL, затем создаём отсутствующих сотрудников.
attempt=0
until /app/migrate; do
  attempt=$((attempt + 1))
  [ "$attempt" -lt 12 ] || exit 1
  sleep 5
done
/app/bootstrap
exec /app/api
