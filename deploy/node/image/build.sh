#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Builds the ready-made image, and the contents of the update, for one kind of
# radio node.
#
#   deploy/node/image/build.sh pc|rpi VERSION CERTIFICATE
#
#   pc    USB stick that installs x86-64 computers with UEFI
#   rpi   memory card for the Raspberry Pi 4, 5 and Zero 2 W
#
# CERTIFICATE belongs to the key that signs updates. Nodes installed from the
# image accept only updates signed with that key. The key itself is not needed
# here: sign.sh uses it afterwards.
#
# Run it as root on Debian 13 or Ubuntu 24.04, after build-deb.sh. It takes the
# radio node from dist/ and writes to dist/. install-tools.sh installs what it needs.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
top=$(cd "$here/../../.." && pwd)
platform=${1:?pc or rpi} version=${2:?the version, such as v0.1.4} certificate=${3:?the certificate file}
case $platform in
pc) arch=amd64 ;;
rpi) arch=arm64 ;;
*) echo "the platform is pc or rpi" >&2 && exit 2 ;;
esac
echo "$version" | grep -qxE 'v[0-9]+\.[0-9]+\.[0-9]+' || { echo "the version must look like v0.1.4" >&2 && exit 2; }
deb=$top/dist/lfm-node_${version#v}_$arch.deb
[ -f "$deb" ] || { echo "$deb is missing; run build-deb.sh $arch $version" >&2 && exit 1; }
openssl x509 -in "$certificate" -noout

work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT
root=$work/root
packages=systemd-sysv,systemd-resolved,systemd-timesyncd,libpam-systemd,udev,dbus,kmod,initramfs-tools,zstd
packages=$packages,nftables,netbase,ca-certificates,openssl,rauc,rauc-service,fdisk,dosfstools,e2fsprogs
packages=$packages,sudo,iproute2,iputils-ping,usbutils,alsa-utils,procps,less
case $platform in
pc) packages=$packages,linux-image-amd64,firmware-realtek,intel-microcode,amd64-microcode,grub-common,shim-signed,grub-efi-amd64-signed ;;
rpi) packages=$packages,linux-image-rpi-v8,raspi-firmware,firmware-brcm80211,wireless-regdb,wpasupplicant,iw ;;
esac

# DEBIAN_MIRROR replaces Debian's own server.
mirror=${DEBIAN_MIRROR:-http://deb.debian.org/debian}
keys=/usr/share/keyrings/debian-archive-keyring.gpg
cat >"$work/sources.list" <<LIST
deb [signed-by=$keys] $mirror trixie main non-free-firmware
deb [signed-by=$keys] $mirror trixie-updates main non-free-firmware
deb [signed-by=$keys] http://security.debian.org/debian-security trixie-security main non-free-firmware
LIST
if [ "$platform" = rpi ]; then
	echo "deb [signed-by=$here/card/raspberrypi.asc] https://archive.raspberrypi.com/debian trixie main" >>"$work/sources.list"
fi
# shellcheck disable=SC2016 # mmdebstrap fills in $1
mmdebstrap --mode=root --variant=minbase --architectures="$arch" --include="$packages" \
	--dpkgopt='path-exclude=/usr/share/man/*' --dpkgopt='path-exclude=/usr/share/locale/*' \
	--dpkgopt='path-exclude=/usr/share/doc/*' --dpkgopt='path-include=/usr/share/doc/*/copyright' \
	--dpkgopt='path-include=/usr/share/doc/lfm-node/*' \
	--customize-hook="copy-in '$deb' /root" \
	--customize-hook='chroot "$1" sh -c "apt-get install -y --no-install-recommends /root/*.deb && rm /root/*.deb"' \
	trixie "$root" - <"$work/sources.list"

cp -r --preserve=mode "$here/files/common/." "$here/files/$platform/." "$root/"
install -m 0644 "$certificate" "$root/etc/rauc/keyring.pem"
cat >"$root/usr/lib/lfmconnect/image.env" <<ENV
LFM_PLATFORM=$platform
LFM_IMAGE_VERSION=$version
ENV
cp "$root/usr/share/lfmconnect/nftables.conf" "$root/etc/nftables.conf"
echo lfm-node >"$root/etc/hostname"
printf '127.0.0.1 localhost\n::1 localhost\n127.0.1.1 lfm-node\n' >"$root/etc/hosts"
: >"$root/etc/fstab"
: >"$root/etc/machine-id"
ln -sf ../run/systemd/resolve/stub-resolv.conf "$root/etc/resolv.conf"
mkdir -p "$root/data" "$root/efi"
# Before it knows the network's time, the clock starts from the day of the build.
touch "$root/usr/lib/clock-epoch"
# Nothing in /etc needs to be brought up to date at the start.
touch "$root/usr" "$root/etc/.updated"

# lfmadmin can sign in only after a person has put a password on the setup drive.
chroot "$root" useradd -m -s /bin/bash -G sudo,audio,systemd-journal lfmadmin
chroot "$root" passwd -l root >/dev/null

chroot "$root" systemctl enable systemd-networkd systemd-resolved systemd-timesyncd nftables \
	data.mount lfm-setup lfm-boot lfm-screen lfm-node \
	lfm-update-install.path lfm-update-restart.path
[ "$platform" != pc ] || chroot "$root" systemctl enable efi.mount
if [ "$platform" = rpi ]; then
	chroot "$root" systemctl enable lfm-wifi
	# Debian's own service would only wait for a program that is not here.
	chroot "$root" systemctl mask wpa_supplicant.service >/dev/null
fi
# Updates come as whole images, so the parts are never updated one by one.
chroot "$root" systemctl mask getty@tty1.service apt-daily.timer apt-daily-upgrade.timer \
	dpkg-db-backup.timer e2scrub_all.timer fstrim.timer systemd-firstboot.service ldconfig.service >/dev/null
[ "$platform" != pc ] || chroot "$root" systemctl mask grub-common.service >/dev/null

# Drivers that a radio node has no use for.
kernel=$(basename "$(echo "$root"/usr/lib/modules/*)")
(cd "$root/usr/lib/modules/$kernel/kernel/drivers" &&
	rm -rf media infiniband isdn iio staging bluetooth \
		gpu/drm/amd gpu/drm/nouveau gpu/drm/radeon gpu/drm/xe gpu/drm/i915 \
		net/ethernet/mellanox net/ethernet/chelsio net/ethernet/qlogic net/ethernet/netronome \
		scsi/lpfc scsi/qla2xxx scsi/qla4xxx scsi/bfa)
# The Raspberry Pi's own Wi-Fi is the only one in use.
wireless=$root/usr/lib/modules/$kernel/kernel/drivers/net/wireless
if [ "$platform" = rpi ]; then
	find "$wireless" -mindepth 1 -maxdepth 1 ! -name broadcom -exec rm -rf {} +
	find "$wireless/broadcom" -mindepth 1 -maxdepth 1 ! -name brcm80211 -exec rm -rf {} +
	find "$root/usr/lib/firmware/brcm" "$root/usr/lib/firmware/cypress" ! -type d ! -name '*mac434[35]*' -delete
else
	rm -rf "$wireless"
fi
rm -rf "${root:?}"/usr/lib/firmware/rtw8* "${root:?}"/usr/lib/firmware/rtlwifi "${root:?}"/usr/lib/firmware/rtl_bt
chroot "$root" depmod "$kernel"
# Raspberry Pi's package would copy the boot files to a partition of its own.
rm -f "$root"/etc/initramfs/post-update.d/*raspi-firmware "$root"/etc/kernel/*.d/*raspi-firmware
chroot "$root" update-initramfs -u -k "$kernel"
# shellcheck disable=SC2016 # dpkg-query fills these in
chroot "$root" dpkg-query -W -f '${source:Package} ${source:Version} ${Package} ${Version}\n' >"$work/packages"

mkdir "$work/bundle"
"$here/$platform.sh" "$root" "$work" "$kernel"

# The list names the source package of every part, for finding its source code.
out=$top/dist/lfmconnect-node-${platform}_${version#v}
cp "$work/packages" "$out.packages.txt"
xz -T0 -2 -c "$work/image" >"$out.img.xz"
bundle=$top/dist/bundle-$platform
rm -rf "${bundle:?}"
mv "$work/bundle" "$bundle"
{
	printf '[update]\ncompatible=lfmconnect-node-%s\nversion=%s\n\n' "$platform" "$version"
	printf '[bundle]\nformat=verity\n\n[image.system]\nfilename=system.img\n'
	[ ! -f "$bundle/boot.img" ] || printf '\n[image.boot]\nfilename=boot.img\n'
} >"$bundle/manifest.raucm"
# Signing is done without root.
[ -z "${SUDO_UID:-}" ] || chown -R "$SUDO_UID:${SUDO_GID:-}" "$bundle" "$out".*
ls -l "$out".* "$bundle"
