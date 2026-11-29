#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# certs.sh: TLS certificate expiry. Read-only.
# Usage: certs [warn-days=30] [host:port ...]   (local files + given endpoints)
set -u
WARN=${1:-30}; shift 2>/dev/null
have() { command -v "$1" >/dev/null 2>&1; }
have openssl || { echo "openssl not installed"; exit 2; }
bad=0
now=$(date +%s)

report() { # label, notAfter string
  local end days
  end=$(date -d "$2" +%s 2>/dev/null) || { echo "?  $1  (unparsable: $2)"; return; }
  days=$(( (end - now) / 86400 ))
  if [ "$days" -lt 0 ];       then echo "EXPIRED  ${days}d  $1"; bad=1
  elif [ "$days" -lt "$WARN" ]; then echo "SOON     ${days}d  $1   <-- renew"; bad=1
  else echo "ok       ${days}d  $1"; fi
}

echo "== Local certificates =="
found=0
for f in /etc/letsencrypt/live/*/cert.pem /etc/ssl/certs/*.crt /etc/pki/tls/certs/*.crt; do
  [ -f "$f" ] || continue
  case "$f" in /etc/ssl/certs/ca-certificates.crt) continue;; esac
  # skip system CA bundle symlinks; only look at non-links outside /usr/share
  [ -L "$f" ] && [ "${f#/etc/letsencrypt}" = "$f" ] && continue
  d=$(openssl x509 -in "$f" -noout -enddate 2>/dev/null | cut -d= -f2) || continue
  [ -n "$d" ] && { report "$f" "$d"; found=1; }
done
[ $found -eq 0 ] && echo "none found"

if [ $# -gt 0 ]; then
  echo; echo "== Endpoints =="
  for ep in "$@"; do
    d=$(echo | timeout 8 openssl s_client -servername "${ep%%:*}" -connect "$ep" 2>/dev/null \
        | openssl x509 -noout -enddate 2>/dev/null | cut -d= -f2)
    if [ -n "$d" ]; then report "$ep" "$d"; else echo "FAIL     $ep (no cert)"; bad=1; fi
  done
fi
exit $bad
