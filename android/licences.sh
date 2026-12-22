#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Prints the licence of LFMconnect, and of everything else that is compiled into
# the Android app.
set -eu
cd "$(dirname "$0")/.."

printf '%s\n\n%s\n\n' "LFMconnect is under the GNU General Public License, version 2 or later. The licences of the work of others follow it." \
  "== GNU General Public License, version 2"
cat LICENSE
echo
GOOS=android GOARCH=arm64 CGO_ENABLED=1 deploy/licences.sh ./phone
# The code that connects Java and Go is made during the build.
printf '\n%s\n\n' "== golang.org/x/mobile"
cat "$(go list -m -f '{{.Dir}}' golang.org/x/mobile)/LICENSE"
