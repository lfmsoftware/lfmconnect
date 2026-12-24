// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Everything that a control node can send to a radio: messages and speech.
#include "no_net.h"
#include "opus.h"

// No packet may cost more time than there is room to play it.
static int frames_of_room(void);
static int counted_decode(OpusDecoder *d, const unsigned char *b, opus_int32 n, opus_int16 *out, int size, int fec) {
    int samples = opus_decode(d, b, n, out, size, fec);
    assert(samples <= frames_of_room() * 320);
    return samples;
}
#define opus_decode counted_decode
#include "../../main/radio.c"
#undef opus_decode

static int frames_of_room(void) { return (int)uxQueueSpacesAvailable(to_play); }

static int64_t clock_us = 1000000, keyed_until;
int64_t esp_timer_get_time(void) { return clock_us; }
void port_init(void) {}
void port_start(void) {}
void port_configure(const radio_setup *s) {}
bool port_ok(void) { return true; }
bool port_squelch(void) { return (clock_us >> 20) & 1; }
void port_key(void) { keyed_until = clock_us + 60000; }
void port_release(void) { keyed_until = 0; }
bool port_ptt(void) { return clock_us < keyed_until; }
void port_describe(char *out, size_t size) { snprintf(out, size, "test"); }

static void start(void) {
    static identity id;
    static bool started;
    if (!started) {
        started = true;
        me = &id;
        lock = xSemaphoreCreateMutex();
        heard = xQueueCreate(10, sizeof(heard_frame));
        to_play = xQueueCreate(QUEUE_FRAMES, FRAME_SAMPLES * sizeof(int16_t));
        int problem;
        encoder = opus_encoder_create(SAMPLE_RATE, 1, OPUS_APPLICATION_VOIP, &problem);
        decoder = opus_decoder_create(SAMPLE_RATE, 1, &problem);
        opus_encoder_ctl(encoder, OPUS_SET_COMPLEXITY(5));
    }
    memset(&path, 0, sizeof path);
    path.fd = -1;
    memset(&framer, 0, sizeof framer);
    memset(&sorter, 0, sizeof sorter);
    decoding = 0;
    opus_decoder_ctl(decoder, OPUS_RESET_STATE);
    xQueueReset(to_play);
    lfm_keyer_init(&keyer, 6000);
}

// The input is a list of messages: the kind, two bytes of length and the
// contents. Heartbeats follow the ticks, so that speech reaches the decoder.
int LLVMFuzzerTestOneInput(const uint8_t *in, size_t left) {
    static websocket w;
    start();
    int64_t keyed_at = -1;
    while (left >= 3) {
        int kind = in[0] % 5;
        size_t n = (size_t)(in[1] << 8 | in[2]) % (WS_MAX + 1);
        in += 3, left -= 3;
        if (n > left) n = left;
        clock_us += 20000;
        heard_frame f = {.call = n & 3};
        for (size_t i = 0; i < FRAME_SAMPLES && n; i++) f.pcm[i] = (int16_t)(in[i % n] * 200);
        radio_heard(f.pcm);
        uint64_t tick = next_tick();
        uint8_t *msg = calloc(1, n + 9);
        lfm_packet p;
        switch (kind) {
        case 0:
        case 1:
            memcpy(msg, in, n);
            got_message(kind ? WS_BINARY : WS_TEXT, msg, n);
            break;
        case 2: // speech over TCP, for spurt 7
            beat(tick, 7, 0);
            if (n > WS_MAX - 8) break;
            msg[7] = 7;
            memcpy(msg + 8, in, n);
            got_message(WS_BINARY, msg, n + 8);
            break;
        case 3: // speech over UDP
            beat(tick, 7, 0);
            if (!lfm_packet_decode(in, n, &p)) break;
            p.spurt = 7, p.beat = 0;
            got_packet(&p);
            break;
        case 4:
            path.offered = n & 1;
            send_speech(&w, &f);
            break;
        }
        free(msg);
        lfm_keyer_check(&keyer, true, now_ms());
        follow(now_ms());
        if (!lfm_keyed(&keyer)) keyed_at = -1;
        else if (keyed_at < 0) keyed_at = now_ms();
        assert(keyed_at < 0 || now_ms() - keyed_at <= 6000 + 20); // the time-out timer
        radio_to_play(f.pcm);
        play_sorted();
        in += n, left -= n;
    }
    return 0;
}
