#!/usr/bin/env bash
set -euo pipefail
if [ "${RENEWED_LINEAGE:-}" = /etc/letsencrypt/live/otklik.157.228.74.13.sslip.io ]; then
  nginx -t
  systemctl reload nginx
fi
