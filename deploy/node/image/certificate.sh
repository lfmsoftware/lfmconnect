#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Prints the public certificate of the key that signs updates.
#   deploy/node/image/certificate.sh >updates.crt
# NODE_UPDATE_KEY is the key file (PKCS #12) in base64, and
# NODE_UPDATE_KEY_PASSWORD opens it. README.md tells how to make them.
set -eu
# A copied value can have a line break at its end.
key=$(printf %s "$NODE_UPDATE_KEY" | tr -d '[:space:]')
KEY_PASSWORD=$(printf %s "$NODE_UPDATE_KEY_PASSWORD" | tr -d '[:space:]')
export KEY_PASSWORD
certificate=$(printf %s "$key" | base64 -d | openssl pkcs12 -passin env:KEY_PASSWORD -nokeys -clcerts | openssl x509) || {
	echo "::error::The key for updates cannot be opened. Check NODE_UPDATE_KEY and NODE_UPDATE_KEY_PASSWORD." >&2
	exit 1
}
printf '%s\n' "$certificate"
fingerprint=$(printf '%s\n' "$certificate" | openssl x509 -outform DER | sha256sum | cut -d' ' -f1)

# Installed nodes accept only updates signed with the key that they know.
expected=$(dirname "$0")/update-key.sha256
if [ ! -f "$expected" ]; then
	echo "::warning::$expected is missing, so nothing checks that this is the right key: $fingerprint" >&2
elif [ "$fingerprint" != "$(tr -d '[:space:]' <"$expected")" ]; then
	echo "::error::This is not the key of the earlier releases. Its fingerprint is $fingerprint." >&2
	exit 1
fi
