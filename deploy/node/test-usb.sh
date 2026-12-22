#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Tests the driver for USB radio interface cards against Linux's own sound and
# HID drivers, with a card made of software, in a virtual computer.
#   deploy/node/test-usb.sh amd64|arm64
# It needs curl, dpkg-deb, xz, cpio and qemu-system-x86 or qemu-system-arm.
set -eu
cd "$(dirname "$0")/../.."
arch=${1:?give the architecture: amd64 or arm64}
mirror=${DEBIAN_MIRROR:-https://deb.debian.org/debian}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fsS "$mirror/dists/trixie/main/binary-$arch/Packages.xz" | xz -dc >"$work/packages"
# fetch PATTERN: unpacks the newest package whose name matches.
fetch() {
	file=$(awk -v p="^Package: $1\$" '$0 ~ p {f=1} f && /^Filename:/ {print $2; f=0}' "$work/packages" | sort -V | tail -n 1)
	curl -fsS -o "$work/p.deb" "$mirror/$file"
	dpkg-deb -x "$work/p.deb" "$work/sys"
}
fetch "linux-image-[0-9.]+[+]deb13-$arch-unsigned"
fetch busybox-static

modules=$(echo "$work"/sys/usr/lib/modules/*)
root=$work/root
mkdir -p "$root/bin" "$root/m"
cp "$work/sys/usr/bin/busybox" "$root/bin/busybox"
# depmod is not needed: modules.dep comes with no package, so list what we use
# in the order in which it must be loaded.
list="lib/crc16 drivers/usb/common/usb-common drivers/usb/core/usbcore drivers/usb/usbip/usbip-core drivers/usb/usbip/vhci-hcd
drivers/hid/hid drivers/hid/usbhid/usbhid drivers/hid/hid-generic sound/soundcore sound/core/snd sound/core/snd-timer
sound/core/snd-pcm sound/core/snd-seq-device sound/core/snd-rawmidi sound/core/snd-hwdep sound/usb/snd-usbmidi-lib
drivers/media/mc/mc sound/usb/snd-usb-audio"
for m in $list; do
	f=$modules/kernel/$m.ko.xz
	if [ -f "$f" ]; then
		xz -dc "$f" >"$root/m/$(basename "$m").ko"
	fi
done
{
	echo '#!/bin/busybox sh'
	echo '/bin/busybox --install -s /bin; export PATH=/bin LFM_TEST_USB=1'
	echo 'mkdir -p /proc /sys /dev /tmp; mount -t proc p /proc; mount -t sysfs s /sys; mount -t devtmpfs d /dev'
	for m in $list; do
		echo "[ ! -f /m/$(basename "$m").ko ] || insmod /m/$(basename "$m").ko"
	done
	echo 'if /test -test.v -test.run "USB|Release|Hangs"; then echo RESULT-OK; fi; poweroff -f'
} >"$root/init"
chmod 0755 "$root/init"
CGO_ENABLED=0 GOOS=linux GOARCH=$arch go test -c -o "$root/test" ./internal/radio/cmedia
(cd "$root" && find . | cpio -o -H newc --quiet | gzip -1) >"$work/initrd"

kernel=$(echo "$work"/sys/boot/vmlinuz-*)
accel=
if [ "$arch" = "$(dpkg --print-architecture)" ] && [ -w /dev/kvm ]; then accel="-accel kvm"; fi
case $arch in
amd64) set -- qemu-system-x86_64 -cpu max -append "console=ttyS0 quiet panic=-1" ;;
arm64) set -- qemu-system-aarch64 -M virt -cpu cortex-a72 -append "console=ttyAMA0 quiet panic=-1" ;;
esac
# shellcheck disable=SC2086 # accel is empty or two words
timeout 300 "$@" -m 1024 -smp 2 $accel -nographic -no-reboot -nic none -kernel "$kernel" -initrd "$work/initrd" | tee "$work/log"
grep -q RESULT-OK "$work/log"
