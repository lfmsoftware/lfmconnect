#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Signs the update that build.sh prepared.
#
#   deploy/node/image/sign.sh pc|rpi VERSION CERTIFICATE KEY
#
# It needs rauc and squashfs-tools. The result goes to dist/.
set -eu
top=$(cd "$(dirname "$0")/../../.." && pwd)
platform=${1:?pc or rpi} version=${2:?the version} certificate=${3:?the certificate file} key=${4:?the key file}
out=$top/dist/lfmconnect-node-${platform}_${version#v}.raucb
rm -f "$out"
rauc bundle --cert="$certificate" --key="$key" "$top/dist/bundle-$platform" "$out"
rauc info --keyring="$certificate" "$out"
