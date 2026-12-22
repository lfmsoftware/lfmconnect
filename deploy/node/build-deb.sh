#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Builds the radio node's Debian package.
#   deploy/node/build-deb.sh amd64|arm64 [version]
# The package is written to dist/.
set -eu
cd "$(dirname "$0")/../.."

arch=${1:?give the architecture: amd64 or arm64}
version=${2:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}
# Debian versions must start with a digit.
debversion=${version#v}
case $debversion in
[0-9]*.*) ;;
*) debversion=0~$debversion ;;
esac

root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
chmod 0755 "$root"
src=deploy/node/package

mkdir -p "$root/usr/bin"
CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
	-ldflags "-s -w -X github.com/lfmsoftware/lfmconnect/internal/version.Version=$version" \
	-o "$root/usr/bin/lfm-node" ./cmd/lfm-node
install -D -m 0644 $src/lfm-node.service "$root/usr/lib/systemd/system/lfm-node.service"
install -D -m 0644 $src/70-lfm-node.rules "$root/usr/lib/udev/rules.d/70-lfm-node.rules"
install -D -m 0755 $src/take-enrolment "$root/usr/lib/lfmconnect/take-enrolment"
install -D -m 0755 $src/nftables.conf "$root/usr/share/lfmconnect/nftables.conf"
install -D -m 0640 $src/node.env "$root/etc/lfmconnect/node.env"

# Debian keeps the full text of the GPL on every computer.
mkdir -p "$root/usr/share/doc/lfm-node"
cat >"$root/usr/share/doc/lfm-node/copyright" <<'EOF'
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: LFMconnect
Source: https://github.com/lfmsoftware/lfmconnect

Files: *
Copyright: © 2026 Kauto Huopio OH2LFM
License: GPL-2.0-or-later
 LFMconnect is free software: you can redistribute it and/or modify it under
 the terms of the GNU General Public License as published by the Free Software
 Foundation, either version 2 of the License, or (at your option) any later
 version.
 .
 It is distributed in the hope that it will be useful, but WITHOUT ANY
 WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR
 A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 .
 The full text is in /usr/share/common-licenses/GPL-2.
 .
 The program also contains libraries of others. Their licences are in
 /usr/share/doc/lfm-node/libraries.txt.
EOF
GOOS=linux GOARCH=$arch deploy/licences.sh ./cmd/lfm-node >"$root/usr/share/doc/lfm-node/libraries.txt"

# A computer that hangs is restarted by its hardware watchdog, if it has one.
mkdir -p "$root/usr/lib/systemd/system.conf.d" "$root/usr/lib/sysusers.d" "$root/DEBIAN"
printf '[Manager]\nRuntimeWatchdogSec=30s\n' >"$root/usr/lib/systemd/system.conf.d/lfm-node.conf"
printf 'u lfm-node - "LFMconnect radio node"\n' >"$root/usr/lib/sysusers.d/lfm-node.conf"

cat >"$root/DEBIAN/control" <<EOF
Package: lfm-node
Version: $debversion
Architecture: $arch
Maintainer: LFMconnect <noreply@example.com>
Depends: systemd, udev, ca-certificates
Recommends: nftables, unattended-upgrades
Section: hamradio
Priority: optional
Description: LFMconnect radio node
 Connects a radio to an LFMconnect control node.
EOF
echo /etc/lfmconnect/node.env >"$root/DEBIAN/conffiles"
cat >"$root/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = configure ]; then
	systemd-sysusers lfm-node.conf
	if [ -d /run/systemd/system ]; then
		udevadm control --reload
		udevadm trigger --subsystem-match=hidraw || true
		systemctl daemon-reload
		systemctl enable lfm-node
		systemctl restart lfm-node
	else
		systemctl enable lfm-node
	fi
fi
EOF
cat >"$root/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = remove ] && [ -d /run/systemd/system ]; then
	systemctl disable --now lfm-node
fi
EOF
chmod 0755 "$root/DEBIAN/postinst" "$root/DEBIAN/prerm"

mkdir -p dist
dpkg-deb --root-owner-group --build "$root" "dist/lfm-node_${debversion}_$arch.deb"
