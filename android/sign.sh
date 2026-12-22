#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Signs the Android app for a release. README.md tells how the key is made.
#   android/sign.sh unsigned.apk signed.apk
# ANDROID_KEY is the key file (PKCS #12) in base64. ANDROID_KEY_PASSWORD opens it.
set -eu
in=$1
out=$2
# Stops at a missing variable. A copied value can have a line break at its end.
key=$(printf %s "$ANDROID_KEY" | tr -d '[:space:]')
password=$(printf %s "$ANDROID_KEY_PASSWORD" | tr -d '[:space:]')
tools=$(find "$ANDROID_HOME/build-tools" -mindepth 1 -maxdepth 1 | sort -V | tail -1)

fail() {
  rm -f "$out"
  echo "::error::$1"
  exit 1
}

work=$(mktemp -d "${RUNNER_TEMP:-/tmp}/sign.XXXXXX")
trap 'rm -rf "$work"' EXIT
printf %s "$key" | base64 -d >"$work/key.p12" || fail "ANDROID_KEY is not base64."

KEY_PASSWORD=$password "$tools/apksigner" sign --ks "$work/key.p12" --ks-type PKCS12 \
  --ks-pass env:KEY_PASSWORD --v4-signing-enabled false --out "$out" "$in" ||
  fail "The app could not be signed. Check ANDROID_KEY and ANDROID_KEY_PASSWORD."
"$tools/zipalign" -c -P 16 4 "$out" || fail "The signed app is not aligned."
"$tools/apksigner" verify --print-certs "$out" >"$work/certificates" || fail "The signature is not valid."
fingerprint=$(sed -n 's/^.*certificate SHA-256 digest: //p' "$work/certificates")

# Phones accept a new version only with the same key as before.
expected=${SIGNING_CERTIFICATE:-$(dirname "$0")/signing-certificate.sha256}
if [ ! -f "$expected" ]; then
  echo "::warning::$expected is missing, so nothing checks that this is the right key: $fingerprint"
elif [ "$fingerprint" != "$(tr -d '[:space:]' <"$expected")" ]; then
  fail "This is not the key of the earlier releases. Its fingerprint is $fingerprint."
fi
echo "Signed with the key $fingerprint."
