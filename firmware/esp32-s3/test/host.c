// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Runs the core on an ordinary computer, for internal/node/esp32_test.go. Each
// line on the input is one step, and each gives one line of output. Bytes are in
// hexadecimal, and "-" stands for none.
#include <inttypes.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "lfm_core.h"

static size_t unhex(const char *s, uint8_t *out, size_t size) {
    size_t n = 0;
    unsigned v;
    if (*s == '-') return 0;
    for (; n < size && sscanf(s, "%2x", &v) == 1; s += 2) out[n++] = (uint8_t)v;
    return n;
}

static void hex(const uint8_t *b, size_t n) {
    if (!n) printf("-");
    for (size_t i = 0; i < n; i++) printf("%02x", b[i]);
}

static void packet(const lfm_packet *p) {
    printf("%d %" PRIu64 " %" PRIu64 " %" PRIu64, p->hears, p->tick, p->beat, p->spurt);
    if (p->has_audio) {
        printf(" %" PRIu32 " ", p->seq);
        hex(p->opus, p->opus_len);
        printf(" ");
        hex(p->earlier, p->earlier_len);
    }
    printf("\n");
}

int main(void) {
    static char line[65536], a[32768], b[32768];
    static uint8_t x[16384], y[16384], z[16384];
    static lfm_keyer k;
    static lfm_window w;
    static lfm_framer f;
    static lfm_sorter s;
    setvbuf(stdout, NULL, _IOLBF, 1 << 16);
    while (fgets(line, sizeof line, stdin)) {
        line[strcspn(line, "\n")] = 0;
        char *arg = line + 1;
        uint64_t u[4] = {0};
        int64_t now = 0;
        int ok = 0;
        lfm_packet p;
        memset(&p, 0, sizeof p);
        switch (line[0]) {
        case 'K': // keyer: start, with the time-out timer
            sscanf(arg, "%" SCNd64, &now);
            lfm_keyer_init(&k, now);
            break;
        case 'F':
            sscanf(arg, "%" SCNd64, &now);
            lfm_keyer_frame(&k, now);
            break;
        case 'T':
            sscanf(arg, "%" SCNd64, &now);
            lfm_keyer_tick(&k, now);
            break;
        case 'B':
            sscanf(arg, "%" SCNu64 " %" SCNu64 " %" SCNu64 " %d %" SCNd64, &u[0], &u[1], &u[2], &ok, &now);
            lfm_keyer_beat(&k, u[0], u[1], u[2], ok, now);
            break;
        case 'C':
            sscanf(arg, "%d %" SCNd64, &ok, &now);
            u[3] = lfm_keyer_check(&k, ok, now);
            break;
        case 'L':
            sscanf(arg, "%" SCNd64, &now);
            lfm_keyer_drop(&k, now);
            break;
        case 'M': // new settings
            sscanf(arg, "%" SCNd64 " %" SCNd64, (int64_t *)&u[0], &now);
            lfm_keyer_limit(&k, (int64_t)u[0], now);
            break;
        case 'W': {
            bool newest;
            sscanf(arg, "%" SCNu64, &u[0]);
            ok = lfm_window_accept(&w, u[0], &newest);
            printf("%d %d\n", ok, ok && newest);
            continue;
        }
        case 'D': // decode a packet
            u[0] = unhex(arg + 1, x, sizeof x);
            if (lfm_packet_decode(x, u[0], &p)) packet(&p);
            else printf("bad\n");
            continue;
        case 'E': // encode one
            sscanf(arg, "%d %" SCNu64 " %" SCNu64 " %" SCNu64 " %" SCNu32 " %32767s %32767s", &ok, &p.tick, &p.beat, &p.spurt, &p.seq, a, b);
            p.hears = ok;
            p.opus = x, p.opus_len = unhex(a, x, sizeof x);
            p.earlier = y, p.earlier_len = unhex(b, y, sizeof y);
            p.has_audio = p.opus_len > 0;
            hex(z, (size_t)lfm_packet_encode(&p, z, sizeof z));
            printf("\n");
            continue;
        case 'G': // speech to send
            sscanf(arg, "%" SCNu64 " %32767s", &u[0], a);
            if (lfm_framer_next(&f, u[0], x, unhex(a, x, sizeof x), &p)) packet(&p);
            else printf("none\n");
            continue;
        case 'S': // speech that came
            sscanf(arg, "%" SCNu64 " %" SCNu32 " %32767s %32767s", &p.spurt, &p.seq, a, b);
            p.has_audio = true;
            p.opus = x, p.opus_len = unhex(a, x, sizeof x);
            p.earlier = y, p.earlier_len = unhex(b, y, sizeof y);
            lfm_sorter_push(&s, &p);
            printf("ok\n");
            continue;
        case 'O': { // speech to play
            size_t n;
            sscanf(arg, "%" SCNd64, &now);
            lfm_pop r = lfm_sorter_pop(&s, now, x, &n);
            if (r == LFM_SPEECH) hex(x, n);
            else printf("%s", r == LFM_LOST ? "lost" : "nothing");
            printf("\n");
            continue;
        }
        case 'R': { // enrolment code
            lfm_enrolment e;
            if (!lfm_parse_enrolment(arg, &e)) {
                printf("bad\n");
                continue;
            }
            printf("%s %u %s %s %" PRId64 " ", e.host, e.port, e.node_id, e.token, e.expires);
            hex(e.ca_hash, 32);
            printf("\n");
            continue;
        }
        case 'H':
            printf("%" PRId64 "\n", lfm_http_date(arg + 1));
            continue;
        case 'J': { // field names, then JSON: follow the names and print the text there
            char *json = strchr(arg + 1, ' ');
            if (!json) return 1;
            *json++ = 0;
            const char *v = json;
            for (char *name = strtok(arg + 1, "."); name; name = strtok(NULL, ".")) v = *name == '#' ? lfm_json_item(v, atoi(name + 1)) : lfm_json_get(v, name);
            if (!v) printf("none\n");
            else if (*v == '"') {
                ok = lfm_json_string(v, a, sizeof a);
                lfm_json_quote(a, b, sizeof b);
                printf("%d %s\n", ok, b);
            }
            else printf("%" PRIu64 " %d\n", lfm_json_u64(v, NULL), lfm_json_true(v));
            continue;
        }
        default:
            return 1;
        }
        printf("%" PRIu64 " %" PRIu64 " %" PRIu64 "\n", k.spurt, k.tick, u[3]);
    }
    return 0;
}
