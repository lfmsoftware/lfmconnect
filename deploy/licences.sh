#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Prints the licences of the work of others that a program contains. Set GOOS and
# GOARCH as when building it.
#   deploy/licences.sh ./cmd/lfm-node
set -eu
cd "$(dirname "$0")/.."
program=${1:?give the program, such as ./cmd/lfm-node}

echo "This LFMconnect program contains the following work of others."
modules=$(go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' "$program" | sort -u)
printf 'Go %s\n%s\n' "$(go env GOROOT)" "$modules" | while read -r name folder; do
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
