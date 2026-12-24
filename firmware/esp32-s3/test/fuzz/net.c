// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Web answers and WebSocket messages, as they come out of the encryption.
#include <assert.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#include "wolfssl/wolfcrypt/settings.h"
#include "wolfssl/ssl.h"

static const uint8_t *input;
static size_t left;

// feed gives the input in pieces of different sizes.
static int feed(void *b, int size) {
    assert(size > 0);
    if (!left) return 0;
    int n = 1 + input[0] % 97 * 20;
    if (n > size) n = size;
    if ((size_t)n > left) n = (int)left;
    memcpy(b, input, (size_t)n);
    input += n, left -= (size_t)n;
    return n;
}
#define wolfSSL_read(ssl, b, size) feed(b, size)
#define wolfSSL_get_error(ssl, result) WOLFSSL_ERROR_SYSCALL
#include "../../main/net.c"

int64_t esp_timer_get_time(void) { return 5; }
bool clock_set(int64_t unix_time) { return true; }

int LLVMFuzzerTestOneInput(const uint8_t *in, size_t n) {
    static websocket w;
    if (!n) return 0;
    input = in + 1, left = n - 1;
    if (in[0] & 1) {
        tls_conn t = {0};
        size_t size = in[0] & 2 ? 300 : 0;
        char *body = malloc(size + 1);
        int64_t date;
        http_reply(&t, body, size, &date);
        free(body);
        return 0;
    }
    memset(&w, 0, sizeof w);
    uint8_t *msg = malloc(WS_MAX + 1);
    while (ws_read(&w, msg, &n) > 0) {
        assert(n <= WS_MAX && !msg[n]);
        if (w.out_len > sizeof w.out / 2) w.out_len = 0; // answers to pings
    }
    free(msg);
    return 0;
}
