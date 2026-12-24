#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Runs the network and radio code of the firmware on a computer, under the
# compiler's checkers for memory errors and undefined behaviour:
#
#   test/check.sh build           makes build/test/node/node, a whole radio node with a
#                                 simulated radio, and the fuzz targets
#   test/check.sh fuzz SECONDS    feeds each fuzz target with changed input
#
# It needs Linux and clang, no ESP-IDF. internal/control/esp32_test.go tests the
# radio node that this makes.
set -eu
cd "$(dirname "$0")/.."
targets="radio setup net core"

if [ "${1:-}" = fuzz ]; then
    out=$PWD/build/test/fuzz
    python3 test/fuzz/seeds.py "$out/seeds"
    for t in $targets; do
        mkdir -p "$out/found/$t"
        (
            cd "$out"
            ok=0
            ./"$t" -max_total_time="${2:-30}" -max_len=8192 -timeout=10 -print_final_stats=1 "found/$t" "seeds/$t" >"$t.log" 2>&1 || ok=$?
            echo $ok >"$t.result"
        ) &
    done
    wait
    failed=0
    for t in $targets; do
        if [ "$(cat "$out/$t.result")" = 0 ]; then
            echo "$t: $(sed -n 's/^stat::number_of_executed_units: *//p' "$out/$t.log") inputs, no error"
        else
            failed=1
            echo "$t: FAILED"
            tail -n 60 "$out/$t.log"
        fi
    done
    exit $failed
fi
if [ "${1:-}" != build ]; then
    echo "usage: $0 build|fuzz [SECONDS]" >&2
    exit 1
fi

./get-deps.sh
top=$PWD
out=$top/build/test
wolfssl=$top/deps/wolfssl
opus=$top/deps/opus
rm -rf "$out"
mkdir -p "$out/include/driver" "$out/include/freertos" "$out/lib" "$out/node" "$out/fuzz"
for h in bootloader_random esp_eth esp_eth_mac_openeth esp_event esp_log esp_mac esp_netif esp_random esp_system esp_timer \
    nvs nvs_flash sdkconfig driver/uart freertos/FreeRTOS freertos/event_groups freertos/queue freertos/semphr freertos/task; do
    echo '#include "esp_idf.h"' >"$out/include/$h.h"
done

checks="-g -O1 -fsanitize=address,undefined -fno-sanitize-recover=undefined"
wolfssl_flags="-DWOLFSSL_USER_SETTINGS -I$top/components/wolfssl -I$wolfssl"
main_flags="-Wall -Wextra -Wno-unused-parameter -Wno-unused-function -Wno-cpp -D_GNU_SOURCE -I$out/include -I$top/test -I$top/core/include -I$top/main -isystem $opus/include $wolfssl_flags"

# list NAME prints one of the lists of source files that Opus comes with.
list() { sed -e ':a' -e '/\\$/N; s/\\\n//; ta' "$opus/$1_sources.mk" | sed -n "s/^$2 *= *//p"; }

# The same files as in components/*/CMakeLists.txt, compiled at the same time.
{
    for f in "$wolfssl"/wolfcrypt/src/*.c "$wolfssl"/src/ssl.c "$wolfssl"/src/internal.c "$wolfssl"/src/tls.c \
        "$wolfssl"/src/tls13.c "$wolfssl"/src/keys.c "$wolfssl"/src/wolfio.c; do
        case $f in *evp.c | *misc.c | *_asm.c | *selftest.c | *fips.c | *async.c) continue ;; esac
        echo "clang $checks -fsanitize=fuzzer-no-link -w $wolfssl_flags -c $f -o $out/lib/wolfssl-$(basename "$f" .c).o"
    done
    for f in $(list celt CELT_SOURCES) $(list silk SILK_SOURCES) $(list silk SILK_SOURCES_FIXED) $(list opus OPUS_SOURCES); do
        echo "clang $checks -fsanitize=fuzzer-no-link -w -DOPUS_BUILD -DFIXED_POINT=1 -DDISABLE_FLOAT_API -DVAR_ARRAYS=1" \
            "-DHAVE_LRINTF -DHAVE_LRINT -DPACKAGE_VERSION=\\\"1.6.1\\\" -I$opus/include -I$opus -I$opus/celt -I$opus/silk" \
            "-I$opus/silk/fixed -I$opus/src -c $opus/$f -o $out/lib/opus-$(echo "$f" | tr / -).o"
    done
    for f in core/*.c; do
        echo "clang $checks -fsanitize=fuzzer-no-link $main_flags -c $f -o $out/lib/core-$(basename "$f").o"
    done
    for f in main identity net enrol radio setup console port_sim; do
        echo "clang $checks $main_flags -c main/$f.c -o $out/node/$f.o"
    done
    echo "clang $checks $main_flags -c test/esp_idf.c -o $out/node/esp_idf.o"
    echo "clang $checks -DLFM_FUZZ $main_flags -c test/esp_idf.c -o $out/fuzz/esp_idf.o"
    for t in $targets; do
        echo "clang $checks -fsanitize=fuzzer-no-link $main_flags -c test/fuzz/$t.c -o $out/fuzz/$t.o"
    done
} | xargs -d '\n' -P "$(nproc)" -I{} sh -c '{}'

clock="-Wl,--wrap=settimeofday -Wl,--wrap=time"
# shellcheck disable=SC2086 # lists of flags
clang $checks $clock "$out"/node/*.o "$out"/lib/*.o -o "$out/node/node" -lm -lpthread
for t in $targets; do
    # shellcheck disable=SC2086
    clang $checks -fsanitize=fuzzer $clock "$out/fuzz/$t.o" "$out/fuzz/esp_idf.o" "$out"/lib/*.o -o "$out/fuzz/$t" -lm -lpthread
done
echo "Made $out/node/node and the fuzz targets."
