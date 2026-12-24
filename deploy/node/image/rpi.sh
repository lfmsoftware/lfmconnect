#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Part of build.sh: makes the memory card for the Raspberry Pi 4, 5 and Zero 2 W.
# The partitions are:
#
#   1  LFMCONNECT  bootcode.bin, autoboot.txt, and the files from the user
#   2  boot A      kernel and firmware
#   3  boot B
#   5  system A
#   6  system B
#   7  data        grows to fill the card at the first start
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=${1:?} work=${2:?} kernel=${3:?}

mkdir "$work/boot" "$work/drive"
cp "$root/boot/vmlinuz-$kernel" "$work/boot/kernel8.img"
cp "$root/boot/initrd.img-$kernel" "$work/boot/initramfs8"
# The Raspberry Pi 4 needs start4 and fixup4, and the Zero 2 W the ones without a
# number. The 5 has its firmware on the board.
firmware=$root/usr/lib/raspi-firmware
cp "$firmware"/start4*.elf "$firmware"/fixup4*.dat "$firmware/start.elf" "$firmware/fixup.dat" "$firmware/LICENCE.broadcom" "$work/boot/"
# The Zero 2 W has no start program on its board, so it is on the first partition,
# which updates do not touch.
cp "$firmware/bootcode.bin" "$work/drive/"
boards=$root/usr/lib/modules/$kernel/dtb
cp "$boards"/broadcom/bcm2711*.dtb "$boards"/broadcom/bcm2712*.dtb "$boards"/broadcom/bcm2710-rpi-zero-2*.dtb "$work/boot/"
cp -r "$boards/overlays" "$work/boot/"
cp "$here/card/config.txt" "$work/boot/"
sh "$root/usr/lib/lfmconnect/cmdline" A >"$work/boot/cmdline.txt"
rm -rf "${root:?}"/boot/* "${root:?}"/usr/lib/raspi-firmware "${root:?}/usr/lib/modules/$kernel/dtb"

mksquashfs "$root" "$work/bundle/system.img" -comp xz -b 256K -noappend -quiet -no-progress
[ "$(stat -c %s "$work/bundle/system.img")" -lt 1000000000 ] || { echo "the system is too large" >&2 && exit 1; }
truncate -s 256M "$work/bundle/boot.img"
mkfs.vfat -F 32 -n LFM-BOOT "$work/bundle/boot.img" >/dev/null
mcopy -s -i "$work/bundle/boot.img" "$work"/boot/* ::

sh "$root/usr/lib/lfmconnect/autoboot" A >"$work/drive/autoboot.txt"
for text in README.txt lfmconnect-wifi.txt; do
	sed '/^# SPDX/d; s/$/\r/' "$here/card/$text" >"$work/drive/$text"
done
truncate -s 64M "$work/fat"
mkfs.vfat -F 32 -n LFMCONNECT "$work/fat" >/dev/null
mcopy -i "$work/fat" "$work"/drive/* ::
truncate -s 32M "$work/data"
mkfs.ext4 -qF -L lfm-data "$work/data"

truncate -s 2720M "$work/image"
sfdisk -q "$work/image" <<TABLE
label: dos
label-id: 0x4c464d32
1 : start=1MiB, size=64MiB, type=c
2 : start=65MiB, size=256MiB, type=c
3 : start=321MiB, size=256MiB, type=c
4 : start=577MiB, type=f
5 : start=578MiB, size=1024MiB, type=83
6 : start=1603MiB, size=1024MiB, type=83
7 : start=2628MiB, size=32MiB, type=83
TABLE
put() { dd if="$1" of="$work/image" bs=1M seek="$2" conv=notrunc,sparse status=none; }
put "$work/fat" 1
put "$work/bundle/boot.img" 65
put "$work/bundle/system.img" 578
put "$work/data" 2628
