#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Signs the update that build.sh prepared.
#   deploy/node/image/sign.sh pc|rpi VERSION CERTIFICATE
# The key comes from NODE_UPDATE_KEY and NODE_UPDATE_KEY_PASSWORD, as in
# certificate.sh, which also printed CERTIFICATE. The result goes to dist/.
set -eu
top=$(cd "$(dirname "$0")/../../.." && pwd)
platform=${1:?pc or rpi} version=${2:?the version} certificate=${3:?the certificate file}
key=$(printf %s "$NODE_UPDATE_KEY" | tr -d '[:space:]')
KEY_PASSWORD=$(printf %s "$NODE_UPDATE_KEY_PASSWORD" | tr -d '[:space:]')
export KEY_PASSWORD
umask 077
work=$(mktemp -d "${RUNNER_TEMP:-/tmp}/sign.XXXXXX")
trap 'rm -rf "${work:?}"' EXIT
printf %s "$key" | base64 -d | openssl pkcs12 -passin env:KEY_PASSWORD -nocerts -nodes -out "$work/key.pem"

out=$top/dist/lfmconnect-node-${platform}_${version#v}.raucb
rm -f "$out"
rauc bundle --cert="$certificate" --key="$work/key.pem" "$top/dist/bundle-$platform" "$out"
rauc info --keyring="$certificate" "$out"
chmod 0644 "$out"
