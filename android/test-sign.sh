#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Tests sign.sh with throwaway keys.
#   android/test-sign.sh unsigned.apk
set -eu
unsigned=$1
sign=$(dirname "$0")/sign.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export SIGNING_CERTIFICATE="$work/certificate"

# The same kind of file that Windows makes with the commands in README.md.
new_key() {
  openssl req -x509 -newkey rsa:2048 -nodes -subj /CN=Throwaway -days 30 \
    -keyout "$work/key" -out "$work/cert" 2>/dev/null
  openssl pkcs12 -export -inkey "$work/key" -in "$work/cert" -passout pass:throw+away/= \
    -keypbe AES-256-CBC -certpbe AES-256-CBC -macalg sha256 | base64
}
must_fail() {
  if "$sign" "$unsigned" "$work/bad.apk" >"$work/log" 2>&1 || [ -e "$work/bad.apk" ]; then
    echo "sign.sh accepted $1"
    exit 1
  fi
}

ANDROID_KEY=$(new_key)
ANDROID_KEY_PASSWORD='throw+away/=
'
export ANDROID_KEY ANDROID_KEY_PASSWORD
openssl x509 -in "$work/cert" -outform DER | sha256sum | cut -d' ' -f1 >"$SIGNING_CERTIFICATE"
"$sign" "$unsigned" "$work/good.apk"

ANDROID_KEY=$(new_key)
must_fail "another key"
ANDROID_KEY_PASSWORD=wrong
must_fail "a wrong password"
echo "Signing works."
