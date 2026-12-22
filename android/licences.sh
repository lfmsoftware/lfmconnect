#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Prints the licence of LFMconnect, and of everything else that is compiled into
# the Android app.
set -eu
cd "$(dirname "$0")/.."

cat <<'EOF'
LFMconnect
© 2026 Kauto Huopio OH2LFM

This program is free software; you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation; either version 2 of the License, or (at your option) any later version.

This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.

Source code: https://github.com/khuopio/lfmconnect

The app also contains the work of others. Their licences are after the GNU General Public License.

== GNU General Public License, version 2

EOF
cat LICENSE

export GOOS=android GOARCH=arm64 CGO_ENABLED=1
modules=$(go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./phone | sort -u)
mobile=$(go list -m -f '{{.Path}} {{.Dir}}' golang.org/x/mobile)
printf 'Go %s\n%s\n%s\n' "$(go env GOROOT)" "$mobile" "$modules" | while read -r name folder; do
  # Without a licence text the build stops.
  text=$(cat "$folder/LICENSE" 2>/dev/null || cat "$folder/LICENSE.txt")
  printf '\n%s\n\n%s\n' "== $name" "$text"

  # Some modules contain files from others, under a second licence.
  for more in "$folder"/LICENSES/BSD-*.txt; do
    [ -e "$more" ] || continue
    printf '\n%s\n\n' "-- $name also has files under this licence, with these copyright holders:"
    id=$(basename "$more" .txt)
    grep -rl --include='*.go' "SPDX-License-Identifier:.*$id" "$folder" |
      xargs sed -n 's/^.*SPDX-FileCopyrightText: //p' | sort -u
    printf '\n%s\n' "$(cat "$more")"
  done
done
