# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

# wolfSSL, for TLS 1.3 with Ed25519. ESP-IDF's own library has no Ed25519.
set(src ${LFM_DEPS}/wolfssl)
file(GLOB crypto ${src}/wolfcrypt/src/*.c)
list(FILTER crypto EXCLUDE REGEX "(evp|misc|_asm|selftest|fips|async)\\.c$")
idf_component_register(SRCS ${crypto} ${src}/src/ssl.c ${src}/src/internal.c ${src}/src/tls.c ${src}/src/tls13.c ${src}/src/keys.c ${src}/src/wolfio.c
  INCLUDE_DIRS . ${src})
target_compile_definitions(${COMPONENT_LIB} PUBLIC WOLFSSL_USER_SETTINGS)
target_compile_options(${COMPONENT_LIB} PRIVATE -O2 -w)
# Its header warns that it takes the small and slow code for Curve25519 on this
# processor, whose compiler can spoil the timing protection of the fast code.
# The small code is what we want.
target_compile_options(${COMPONENT_LIB} PUBLIC -Wno-cpp)
