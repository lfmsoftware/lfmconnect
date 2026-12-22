#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Part of build.sh: makes the USB stick for x86-64 computers. It has one drive
# that every computer can open, for the enrolment code, and the system itself.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=${1:?} work=${2:?} kernel=${3:?}

# GRUB reads the kernel straight from the system partition.
mv "$root/boot/vmlinuz-$kernel" "$work/vmlinuz"
mv "$root/boot/initrd.img-$kernel" "$work/initrd.img"
rm -rf "${root:?}"/boot/* "${root:?}"/vmlinuz* "${root:?}"/initrd.img*
mv "$work/vmlinuz" "$work/initrd.img" "$root/"

# Debian's signed boot loader also starts with Secure Boot on.
boot=$root/usr/lib/lfmconnect/efi/EFI
mkdir -p "$boot/BOOT" "$boot/debian"
cp "$root/usr/lib/shim/shimx64.efi.signed" "$boot/BOOT/BOOTX64.EFI"
cp "$root/usr/lib/grub/x86_64-efi-signed/grubx64.efi.signed" "$boot/BOOT/grubx64.efi"
cp "$here/stick/grub-disk.cfg" "$boot/debian/grub.cfg"
rm -rf "${root:?}"/usr/lib/shim "${root:?}"/usr/lib/grub "${root:?}"/usr/share/grub

mksquashfs "$root" "$work/bundle/system.img" -comp xz -b 256K -Xbcj x86 -noappend -quiet -no-progress
[ "$(stat -c %s "$work/bundle/system.img")" -lt 1900000000 ] || { echo "the system is too large" >&2 && exit 1; }

mkdir "$work/drive"
cp -r "$root/usr/lib/lfmconnect/efi/EFI" "$work/drive/"
cp "$here/stick/grub-stick.cfg" "$work/drive/EFI/debian/grub.cfg"
sed '/^# SPDX/d; s/$/\r/' "$here/stick/README.txt" >"$work/drive/README.txt"
truncate -s 64M "$work/fat"
mkfs.vfat -F 32 -n LFMCONNECT "$work/fat" >/dev/null
mcopy -s -i "$work/fat" "$work"/drive/* ::

size=$((($(stat -c %s "$work/bundle/system.img") + 1048575) / 1048576))
truncate -s $((1 + 64 + size))M "$work/image"
sfdisk -q "$work/image" <<TABLE
label: dos
label-id: 0x4c464d31
start=1MiB, size=64MiB, type=c, bootable
size=${size}MiB, type=83
TABLE
dd if="$work/fat" of="$work/image" bs=1M seek=1 conv=notrunc status=none
dd if="$work/bundle/system.img" of="$work/image" bs=1M seek=65 conv=notrunc status=none
