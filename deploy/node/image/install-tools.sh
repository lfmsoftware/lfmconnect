#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Installs on Ubuntu 24.04 or Debian 13 what the other scripts here need.
set -eu
sudo apt-get update -q
sudo apt-get install -yq --no-install-recommends arch-test debian-archive-keyring dosfstools e2fsprogs \
	fdisk mmdebstrap mtools openssl rauc squashfs-tools xz-utils
