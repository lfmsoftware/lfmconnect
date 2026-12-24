// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The part of the radio node that needs no hardware and no network. It does
// the same as internal/link and internal/node/keyer.go in the Go radio node, and
// internal/node/esp32_test.go runs both side by side to prove it.
//
// Nothing here allocates memory or reads a clock. Times are milliseconds from
// any start, given by the caller. Nothing here is safe for concurrent use.
#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

// Limits shared with the control node, from internal/link.
#define LFM_BEAT_MS 200      // between ticks
#define LFM_RELAXED_MS 1000  // the same on the WebSocket, while UDP works
#define LFM_MAX_AGE_MS 800   // the oldest tick that still allows transmitting
#define LFM_MAX_SILENCE_MS 800 // the longest that the card may stay silent
#define LFM_PATH_TIMEOUT_MS 1000
#define LFM_DEAD_MS 5000     // silence after which the WebSocket is closed
#define LFM_DEAD_BESIDE_UDP_MS 15000
#define LFM_MAX_DATAGRAM 1200
#define LFM_PACKET_MARK 12
#define LFM_MAX_OPUS 512     // our own packets are about 80 bytes

// ---- JSON, only what the control node's messages need

// lfm_json_get finds a field of the object at json and returns its value, or
// NULL. It looks at that object only, not at objects inside it. A text that is
// damaged before the field gives NULL.
const char *lfm_json_get(const char *json, const char *field);
// lfm_json_item returns item n of the array at json, or NULL.
const char *lfm_json_item(const char *json, int n);
// lfm_json_u64 reads a whole number of at least 0. ok may be NULL.
uint64_t lfm_json_u64(const char *value, bool *ok);
bool lfm_json_true(const char *value);
// lfm_json_string copies a text and returns its length, or -1 if it is not a
// text or does not fit. out always ends with 0.
int lfm_json_string(const char *value, char *out, size_t size);
// lfm_json_bytes decodes a text that holds base64.
int lfm_json_bytes(const char *value, uint8_t *out, size_t size);
// lfm_json_quote writes s as a JSON text with its quotes. It returns the
// length, or -1 if it does not fit.
int lfm_json_quote(const char *s, char *out, size_t size);

// lfm_base64 decodes n characters, with or without padding. url chooses the
// alphabet for web addresses. It returns the length, or -1.
int lfm_base64(const char *s, size_t n, bool url, uint8_t *out, size_t size);

// ---- Enrolment code

typedef struct {
    char host[128];
    uint16_t port;
    uint8_t ca_hash[32];
    char node_id[64];
    char token[128]; // still base64, as the request needs it
    int64_t expires; // Unix time
} lfm_enrolment;

// lfm_parse_address splits "host:port" or "[v6]:port".
bool lfm_parse_address(const char *address, char *host, size_t size, uint16_t *port);
bool lfm_parse_enrolment(const char *code, lfm_enrolment *e);

// lfm_http_date reads the time in a Date header, such as "Thu, 24 Dec 2026
// 10:57:01 GMT". It returns Unix time, or 0.
int64_t lfm_http_date(const char *s);

// ---- Keyer: the only code that keys the transmitter

#define LFM_TICKS 32
// A transmitter may be on for LFM_MAX_AIR_MS in all. Time off the air gives the
// same time back. When it is used up, the transmitter rests for LFM_AIR_REST_MS.
#define LFM_MAX_AIR_MS (20 * 60 * 1000)
#define LFM_AIR_REST_MS (60 * 1000)

typedef enum {
    LFM_KEEP,
    LFM_RELEASED,       // the control node said so
    LFM_LINK_LOST,
    LFM_TIMED_OUT,      // the time-out timer
    LFM_NO_BEAT,        // no fresh heartbeat
    LFM_CARD_SILENT,    // the audio codec stopped
    LFM_CARD_LOST,
    LFM_AIR_USED,       // on the air for too long in all
} lfm_why;

typedef struct {
    int64_t max_tx;     // ms
    uint64_t tick;
    struct { uint64_t tick; int64_t at; } sent[LFM_TICKS];
    uint64_t spurt;     // being transmitted, or 0
    uint64_t blocked;   // a spurt that may not key the radio any more
    uint64_t beats;     // the newest beat of this connection
    int64_t keyed_at, fresh, heard;
    int64_t air, air_at; // time on the air, and when it was right
    bool has_heard, resting;
    lfm_why why;        // the last release
} lfm_keyer;

void lfm_keyer_init(lfm_keyer *k, int64_t max_tx_ms);
// lfm_keyer_limit releases PTT and changes the time-out timer. It forgets nothing
// that limits the transmitter, or a control node could get around the limits by
// changing the settings.
void lfm_keyer_limit(lfm_keyer *k, int64_t max_tx_ms, int64_t now);
// lfm_keyer_frame notes that the card has delivered audio.
void lfm_keyer_frame(lfm_keyer *k, int64_t now);
uint64_t lfm_keyer_tick(lfm_keyer *k, int64_t now);
// lfm_keyer_beat handles a heartbeat. n is 0 from old control nodes. card_ok is
// false when the card is gone.
void lfm_keyer_beat(lfm_keyer *k, uint64_t tick, uint64_t spurt, uint64_t n, bool card_ok, int64_t now);
// lfm_keyer_check applies the rules. It must be called often. It returns
// a spurt that was cut for transmitting too long, or 0.
uint64_t lfm_keyer_check(lfm_keyer *k, bool card_ok, int64_t now);
void lfm_keyer_drop(lfm_keyer *k, int64_t now);
// The radio is keyed exactly while k->spurt is not 0.
static inline bool lfm_keyed(const lfm_keyer *k) { return k->spurt != 0; }

// ---- Packets

typedef struct {
    bool hears;         // the sender gets our packets
    uint64_t tick, beat, spurt;
    bool has_audio;
    uint32_t seq;
    const uint8_t *opus, *earlier;
    size_t opus_len, earlier_len;
} lfm_packet;

// lfm_packet_encode writes a packet without its mark. It returns the length, or
// -1 if it does not fit.
int lfm_packet_encode(const lfm_packet *p, uint8_t *out, size_t size);
// lfm_packet_decode reads one, also without its mark. The audio points into b.
bool lfm_packet_decode(const uint8_t *b, size_t n, lfm_packet *p);

// lfm_window refuses packets that have come before.
typedef struct { uint64_t newest, seen; } lfm_window;
bool lfm_window_accept(lfm_window *w, uint64_t counter, bool *newest);

// lfm_framer numbers the speech of each call and adds the copies.
typedef struct {
    uint64_t spurt;
    uint32_t seq;
    struct { uint8_t d[LFM_MAX_OPUS]; size_t n; } last[2];
    uint8_t copy[LFM_MAX_OPUS];
} lfm_framer;
// lfm_framer_next fills in p, whose copy points into f until the next call. n of 0 stands for a packet that could not be made; then it returns false.
bool lfm_framer_next(lfm_framer *f, uint64_t spurt, const uint8_t *opus, size_t n, lfm_packet *p);

// lfm_sorter puts speech in order, fills gaps from the copies and gives up on
// what does not come.
#define LFM_HELD 16
typedef struct {
    bool started, waiting;
    uint64_t spurt;
    uint32_t next, lost;
    int64_t since;
    struct { bool used; uint32_t seq; size_t n; uint8_t d[LFM_MAX_OPUS]; } held[LFM_HELD];
} lfm_sorter;
void lfm_sorter_push(lfm_sorter *s, const lfm_packet *p);
typedef enum { LFM_NOTHING, LFM_SPEECH, LFM_LOST } lfm_pop;
// lfm_sorter_pop gives the next 20 ms. LFM_LOST stands for speech that was lost.
lfm_pop lfm_sorter_pop(lfm_sorter *s, int64_t now, uint8_t *out, size_t *n);
