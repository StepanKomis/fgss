#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Dev/test script (not installed): prints every argument in brackets so
# quoting problems between fgss, ssh and the remote shell are visible.
printf 'argc=%d\n' "$#"
for a in "$@"; do
  printf '[%s]\n' "$a"
done
