// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// What of wolfSSL is built: TLS 1.3 as a client, with Ed25519 certificates.
#pragma once
#define WOLFSSL_GENERAL_ALIGNMENT 4
#define SINGLE_THREADED
#define WOLFSSL_USER_IO
#define NO_FILESYSTEM
#define NO_WRITEV
#define NO_MAIN_DRIVER
#define SIZEOF_LONG __SIZEOF_LONG__ // 4 on the chip, 8 in the tests on a computer
#define SIZEOF_LONG_LONG 8
#define WOLFSSL_TLS13
#define WOLFSSL_NO_TLS12
#define NO_OLD_TLS
#define HAVE_TLS_EXTENSIONS
#define HAVE_SUPPORTED_CURVES
#define HAVE_EXTENDED_MASTER
#define HAVE_SNI
#define HAVE_HKDF
#define HAVE_AEAD
#define HAVE_AESGCM
#define GCM_SMALL
#define HAVE_CHACHA
#define HAVE_POLY1305
#define HAVE_CURVE25519
#define CURVE25519_SMALL
#define HAVE_ED25519
#define ED25519_SMALL
#define HAVE_ED25519_KEY_EXPORT
#define HAVE_ED25519_KEY_IMPORT
#define WOLFSSL_SHA512
#define WOLFSSL_SHA384
#define NO_RSA
#define NO_DH
#define NO_DSA
#define NO_RC4
#define NO_MD4
#define NO_MD5
#define NO_DES3
#define NO_PSK
#define NO_SHA
#define NO_PWDBASED
#define NO_OLD_SHA_NAMES
#define WC_NO_ASYNC_THREADING
#define WOLFSSL_CERT_GEN
#define WOLFSSL_CERT_REQ
#define SESSION_CERTS
#define KEEP_PEER_CERT
#define WOLFSSL_BASE64_ENCODE
#define WOLFSSL_SMALL_STACK
#define NO_SESSION_CACHE
#define NO_ERROR_QUEUE
#define WOLFSSL_NO_KYBER

// Each connection belongs to one task, and handshakes take turns (net.c).
extern int lfm_random_seed(unsigned char *out, unsigned int n);
#define CUSTOM_RAND_GENERATE_SEED lfm_random_seed
