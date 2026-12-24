#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Fetches the source code of the libraries into deps/. Each is pinned to a
# commit, whose name is a checksum of its contents.
set -eu
cd "$(dirname "$0")"
mkdir -p deps

get() { # folder, commit, repository
    if [ "$(git -C "deps/$1" rev-parse HEAD 2>/dev/null)" = "$2" ]; then return; fi
    rm -rf "deps/$1"
    git init -q "deps/$1"
    git -C "deps/$1" fetch -q --depth 1 "$3" "$2"
    git -C "deps/$1" -c advice.detachedHead=false checkout -q FETCH_HEAD
}

get wolfssl e45c9bb894c69176b7c1b8c45aa04fbe258a3370 https://github.com/wolfSSL/wolfssl     # 5.9.6
get opus 22244de5a79bd1d6d623c32e72bf1954b56235be https://github.com/xiph/opus              # 1.6.1
get esp-eth-drivers 97a8b6d5070313f191069e6f9eb72d8c74b9f2ea https://github.com/espressif/esp-eth-drivers
