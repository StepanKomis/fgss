#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# quick.sh: one-line health summary. Exit 1 if any threshold is exceeded.
# Usage: quick [disk%=85] [mem%=90] [load-per-core=1.5]
set -u
DISK_MAX=${1:-85}; MEM_MAX=${2:-90}; LOAD_MAX=${3:-1.5}
have() { command -v "$1" >/dev/null 2>&1; }
bad=0

load=$(cut -d' ' -f1 /proc/loadavg)
cores=$(nproc)
awk -v l="$load" -v c="$cores" -v m="$LOAD_MAX" 'BEGIN{exit !(l/c > m)}' && bad=1

mem=$(free | awk '/^Mem:/ {printf "%d", ($2-$7)*100/$2}')
[ "${mem:-0}" -gt "$MEM_MAX" ] && bad=1

disk=$(df -P -x tmpfs -x devtmpfs -x squashfs -x overlay 2>/dev/null \
  | awk 'NR>1 && $6 !~ /^\/(tmp\/\.mount_|snap\/|run\/user\/)/ {u=$5; sub("%","",u); if (u+0>m) m=u+0} END{print m+0}')
[ "$disk" -gt "$DISK_MAX" ] && bad=1

failed=0
if have systemctl; then
  failed=$(systemctl --failed --no-legend --no-pager 2>/dev/null | grep -c .)
fi
[ "$failed" -gt 0 ] && bad=1

reboot=no
[ -f /var/run/reboot-required ] && reboot=yes

printf '%s | %s | load %s/%s | mem %s%% | disk %s%% | failed %s | reboot %s\n' \
  "$([ $bad -eq 0 ] && echo OK || echo WARN)" "$(hostname)" "$load" "$cores" \
  "$mem" "$disk" "$failed" "$reboot"
exit $bad
