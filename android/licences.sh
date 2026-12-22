#!/bin/sh
# Prints the licences of everything that is compiled into the Android app.
set -eu
cd "$(dirname "$0")/.."

echo "LFMconnect contains the following work of others."
{
  echo "Go $(go env GOROOT)"
  go list -m -f '{{.Path}} {{.Dir}}' golang.org/x/mobile
  GOOS=android GOARCH=arm64 CGO_ENABLED=1 go list -deps \
    -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./phone | sort -u
} | while read -r name folder; do
  # Without a licence text the build stops.
  text=$(cat "$folder/LICENSE" 2>/dev/null || cat "$folder/LICENSE.txt")
  printf '\n%s\n\n%s\n' "== $name" "$text"
done
