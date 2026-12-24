#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Builds the firmware in build/board, build/bench or build/emulator. It needs ESP-IDF 6.1.1,
# for example from Docker, started from the top folder of the repository:
#
#   docker run --rm -v "$PWD:/lfm" -w /lfm espressif/idf:v6.1.1 firmware/esp32-s3/build.sh board
#
# The bench kind has commands that stop the program on purpose.
set -eu
cd "$(dirname "$0")"
kind=${1:-board}
defaults=sdkconfig.defaults
case $kind in
board) ;;
bench) defaults="$defaults;sdkconfig.bench" ;;
emulator) defaults="$defaults;sdkconfig.emulator" ;;
*)
    echo "usage: $0 board|bench|emulator" >&2
    exit 1
    ;;
esac
if [ "$kind" = emulator ]; then
    # The emulator never reports that the chip's clock is calibrated, and
    # ESP-IDF would wait for that for ever.
    clock=$IDF_PATH/components/esp_hal_clock/esp32s3/include/hal/clk_tree_ll.h
    waits='return REG_GET_BIT(I2C_MST_ANA_CONF0_REG, I2C_MST_BBPLL_CAL_DONE);'
    if grep -qF "$waits" "$clock"; then
        if [ "${LFM_PATCH_IDF:-}" != 1 ]; then
            echo "This changes one line of ESP-IDF in $IDF_PATH, which must not be used for real boards afterwards." >&2
            echo "Set LFM_PATCH_IDF=1 if that is a copy for the emulator, such as a container." >&2
            exit 1
        fi
        sed -i "s/$waits/return true;/" "$clock"
    fi
fi
./get-deps.sh
export IDF_COMPONENT_MANAGER=0 # nothing but what get-deps.sh pins
mkdir -p "build/$kind"
idf.py -B "build/$kind" -D SDKCONFIG="build/$kind/sdkconfig" -D SDKCONFIG_DEFAULTS="$defaults" build
cd "build/$kind"
if [ "$kind" = emulator ]; then
    python -m esptool --chip esp32s3 merge-bin --pad-to-size 8MB -o flash.bin @flash_args
    exit
fi

# What to hand over: the whole flash memory for a new board, the program alone
# for a later version, and the licences of everything inside.
rm -rf out
mkdir -p out/licences
name=lfm-node-esp32s3
if [ "$kind" = bench ]; then name=$name-bench; fi
python -m esptool --chip esp32s3 merge-bin -o out/$name-new-board.bin @flash_args
cp lfm-node-esp32s3.bin out/$name-program.bin
top=../..
cp $top/../../LICENSE out/licences/lfmconnect.txt
cp $top/deps/wolfssl/COPYING out/licences/wolfssl.txt
cp $top/deps/opus/COPYING out/licences/opus.txt
cp $top/deps/esp-eth-drivers/w5500/LICENSE out/licences/esp-eth-drivers.txt
cp "$IDF_PATH/LICENSE" out/licences/esp-idf.txt
cp "$IDF_PATH/docs/en/COPYRIGHT.rst" out/licences/esp-idf-parts.txt
