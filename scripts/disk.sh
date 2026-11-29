#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# disk.sh: disk space, inodes, biggest dirs, deleted-but-open files. Read-only.
set -u
section() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }
have()    { command -v "$1" >/dev/null 2>&1; }
FS="-x tmpfs -x devtmpfs -x squashfs -x overlay"

section "Space (>80% flagged)"
# shellcheck disable=SC2086
df -hP $FS 2>/dev/null | awk 'NR==1{print;next}
  $6 ~ /^\/(tmp\/\.mount_|snap\/|run\/user\/)/ {next}
  {u=$5; sub("%","",u); print $0 (u+0>80 ? "   <-- HIGH" : "")}'

section "Inodes (>80% flagged)"
# shellcheck disable=SC2086
df -iP $FS 2>/dev/null | awk 'NR==1{print;next}
  $6 ~ /^\/(tmp\/\.mount_|snap\/|run\/user\/)/ {next}
  $2>0 {u=$5; sub("%","",u); print $0 (u+0>80 ? "   <-- HIGH" : "")}'

section "Biggest dirs under /var (top 8)"
du -xh --max-depth=2 /var 2>/dev/null | sort -rh | head -8

section "Biggest dirs under /home (top 5)"
du -xh --max-depth=1 /home 2>/dev/null | sort -rh | head -5

section "Deleted but still open (top 10)"
if have lsof; then
  lsof -nP +L1 2>/dev/null | awk 'NR==1 || $7>1048576' | head -10
else
  echo "lsof not installed"
fi
