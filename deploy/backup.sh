#!/usr/bin/env bash
set -euo pipefail
umask 077
root=/opt/otklik
directory="$root/backups"
test -d "$root/current"
install -d -m 700 "$directory"
stamp=$(date -u +%Y%m%dT%H%M%SZ)
archive="$directory/otklik-$stamp.dump"
test ! -e "$archive"
docker exec otklik-db-1 pg_dump -U otklik -d otklik -Fc > "$archive.partial"
test -s "$archive.partial"
docker exec -i otklik-db-1 pg_restore --list < "$archive.partial" >/dev/null
mv "$archive.partial" "$archive"
sha256sum "$archive" > "$archive.sha256"
echo "Backup verified: $(basename "$archive")"
