#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Makes a USB installer that turns an x86-64 computer into a radio node.
#
#   deploy/node/make-installer.sh -i debian-13-amd64-netinst.iso \
#       -d dist/lfm-node_..._amd64.deb [-e enrol.txt] [-n hostname] [-o out.iso]
#
# It needs xorriso and openssl. The result holds the enrolment code, so treat
# the USB stick as secret until the node has started for the first time.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
usage() {
	sed -n '5,11s/^# \{0,1\}//p' "$0" >&2
	exit 2
}
iso='' deb='' enrol='' name=lfm-node out=lfm-node-installer.iso
while getopts i:d:e:n:o: o; do
	case $o in
	i) iso=$OPTARG ;;
	d) deb=$OPTARG ;;
	e) enrol=$OPTARG ;;
	n) name=$OPTARG ;;
	o) out=$OPTARG ;;
	*) usage ;;
	esac
done
if [ ! -f "$iso" ] || [ ! -f "$deb" ]; then usage; fi
case $name in
'' | *[!a-z0-9-]*) echo "The host name may only have a-z, 0-9 and -." >&2 && exit 1 ;;
esac
if [ -n "$enrol" ]; then
	grep -q '^lfm1\.' "$enrol" || { echo "$enrol is not an enrolment code." >&2 && exit 1; }
fi
[ ! -e "$out" ] || { echo "$out already exists." >&2 && exit 1; }

umask 077
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/lfmconnect"
password=$(openssl rand -hex 8)
hash=$(printf %s "$password" | openssl passwd -6 -stdin)
sed -e "s|@HOSTNAME@|$name|" -e "s|@PASSWORD@|$hash|" "$here/preseed.cfg" >"$work/lfmconnect/preseed.cfg"
cp "$here/choose-disk" "$here/finish" "$deb" "$work/lfmconnect/"
[ -z "$enrol" ] || cp "$enrol" "$work/lfmconnect/enrol.txt"

# The installer only reads these, and the ISO keeps the permissions.
chmod 0755 "$work/lfmconnect"
chmod 0644 "$work"/lfmconnect/*

# There is no countdown: installing erases the disk, so a person must choose it.
cat >"$work/grub.cfg" <<'EOF'
set timeout=-1
set default=0
menuentry "Do nothing: restart the computer" { reboot }
menuentry "Install an LFMconnect radio node. THIS ERASES THE COMPUTER'S DISK" {
	linux /install.amd/vmlinuz auto=true priority=critical preseed/file=/cdrom/lfmconnect/preseed.cfg vga=788 --- quiet
	initrd /install.amd/initrd.gz
}
EOF

xorriso -indev "$iso" -outdev "$out" -boot_image any replay \
	-map "$work/lfmconnect" /lfmconnect \
	-map "$work/grub.cfg" /boot/grub/grub.cfg \
	-commit 2>"$work/log" || {
	cat "$work/log" >&2
	rm -f "$out"
	exit 1
}

cat <<EOF
Made $out

Local administrator on the radio node, for use with a screen and keyboard:
  user      lfmadmin
  password  $password
Write the password down now. It is not saved anywhere else.
EOF
