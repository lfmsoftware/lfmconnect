// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The parts of core/ that read what others wrote.
#include <assert.h>
#include <stdlib.h>
#include <string.h>

#include "lfm_core.h"

static void enrolment(const char *text) {
    lfm_enrolment e;
    char host[64], *code = malloc(strlen(text) + 6);
    uint16_t port;
    strcpy(code, "lfm1.");
    strcat(code, text);
    lfm_parse_enrolment(code, &e);
    free(code);
    lfm_parse_address(text, host, sizeof host, &port);
    lfm_http_date(text);
}

static void json(const char *text) {
    char s[64];
    uint8_t b[64];
    const char *v = lfm_json_get(text, "a");
    lfm_json_string(v, s, sizeof s);
    lfm_json_bytes(v, b, sizeof b);
    lfm_json_u64(v, 0);
    for (int i = 0; i < 4; i++) lfm_json_string(lfm_json_item(v, i), s, 8);
    lfm_json_quote(text, s, sizeof s);
}

static void packet(const uint8_t *in, size_t n) {
    lfm_packet p, again;
    uint8_t out[4096];
    if (n > 2000 || !lfm_packet_decode(in, n, &p)) return;
    int size = lfm_packet_encode(&p, out, sizeof out);
    assert(size > 0 && lfm_packet_decode(out, (size_t)size, &again));
    assert(again.spurt == p.spurt && again.earlier_len == p.earlier_len);
    lfm_packet_encode(&p, out, 20);
}

// Packets with their length in front, and the time between them.
static void sorter(const uint8_t *in, size_t n) {
    static lfm_sorter s;
    memset(&s, 0, sizeof s);
    int64_t now = 0;
    while (n >= 2) {
        size_t size = in[0] * 3;
        now += in[1];
        in += 2, n -= 2;
        if (size > n) size = n;
        uint8_t *copy = malloc(size + 1), out[LFM_MAX_OPUS];
        memcpy(copy, in, size);
        lfm_packet p;
        if (lfm_packet_decode(copy, size, &p)) lfm_sorter_push(&s, &p);
        free(copy);
        size_t got;
        for (int i = 0; lfm_sorter_pop(&s, now, out, &got) != LFM_NOTHING; i++) assert(got <= LFM_MAX_OPUS && i < 200);
        in += size, n -= size;
    }
}

int LLVMFuzzerTestOneInput(const uint8_t *in, size_t n) {
    if (!n) return 0;
    char *text = malloc(n);
    memcpy(text, in + 1, n - 1);
    text[n - 1] = 0;
    switch (in[0] % 4) {
    case 0: enrolment(text); break;
    case 1: json(text); break;
    case 2: packet((uint8_t *)text, n - 1); break;
    case 3: sorter((uint8_t *)text, n - 1); break;
    }
    free(text);
    return 0;
}
