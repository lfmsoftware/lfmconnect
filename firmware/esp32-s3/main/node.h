// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// What the parts of the firmware need from each other.
#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#include "esp_log.h"
#include "esp_timer.h"
#include "lfm_core.h"
#include "sdkconfig.h"

#define SAMPLE_RATE 16000
#define FRAME_SAMPLES (SAMPLE_RATE / 50)
#define CARD_ID "esp32-s3"

static inline int64_t now_ms(void) { return esp_timer_get_time() / 1000; }

// ---- identity.c: what the node needs to connect

typedef struct {
    char host[128];
    uint16_t port;
    char node_id[64];
    uint8_t key[128], cert[1024], ca[1024]; // DER
    uint16_t key_len, cert_len, ca_len;
} identity;

void identity_init(void);
bool identity_load(identity *id);
bool identity_save(const identity *id);
void identity_forget(void);
// clock_set sets the clock from an authenticated control node. It refuses a
// time before this firmware was built or long before one that clock_keep saved.
bool clock_set(int64_t unix_time);
// clock_keep saves the time. Call it only after a normal sign-in, which proves
// that the certificates are good at that time. Otherwise one wrong answer, far in
// the future, would make the node refuse the right time for ever.
void clock_keep(void);

// ---- net.c: Ethernet, TLS and WebSocket

typedef struct WOLFSSL_CTX WOLFSSL_CTX;
typedef struct WOLFSSL WOLFSSL;

typedef enum {
    TRUST_NOBODY,    // only to look at the certificates
    TRUST_ANY_DATE,  // the cluster's CA, before the clock is right
    TRUST_CA,
} trust;

typedef struct {
    WOLFSSL_CTX *ctx;
    WOLFSSL *ssl;
    int fd;
    int64_t deadline; // for calls that wait, in now_ms
} tls_conn;

void net_start(void);
bool net_wait(int ms);
bool tls_open(tls_conn *t, const identity *id, trust how, bool sign_in);
void tls_close(tls_conn *t);
bool tls_write_all(tls_conn *t, const void *b, size_t n);
// http_reply reads the head and up to size-1 bytes of the body. It returns the
// status, or -1. date may be NULL.
int http_reply(tls_conn *t, char *body, size_t size, int64_t *date);
// clock_from_control asks the control node for the time.
bool clock_from_control(const identity *id);

#define WS_MAX 4096
typedef struct {
    tls_conn t;
    uint8_t in[WS_MAX + 16], out[6144], chunk[1400];
    size_t in_len, out_at, out_len, chunk_len;
    int64_t stuck_since;
} websocket;

bool ws_open(websocket *w, const identity *id, const char *path);
void ws_close(websocket *w);
enum { WS_LOST = -1, WS_NONE = 0, WS_TEXT = 1, WS_BINARY = 2, WS_OTHER = 9 };
// ws_send queues a message, or drops it if the link is stuck.
bool ws_send(websocket *w, int kind, const void *b, size_t n);
// ws_pump sends what is queued, without waiting. It returns false on a lost link.
bool ws_pump(websocket *w);
// ws_read returns the next message, without waiting. msg needs WS_MAX + 1 bytes
// and ends with 0.
int ws_read(websocket *w, uint8_t *msg, size_t *n);

typedef struct { int wait; int64_t started; } backoff;
void backoff_start(backoff *b);
void backoff_wait(backoff *b);

// ---- enrol.c

// enrol joins a cluster and saves the new identity. problem tells why not.
bool enrol(const char *code, char *problem, size_t size);

// ---- radio.c: the radio, its rules and its link

typedef struct {
    char id[64], card[64], profile[32];
    int rx_level, tx_level;
    bool rx_boost, squelch_high, duplex;
    int talk_limit;
} radio_setup;

void radio_start(const identity *id);
// radio_apply makes the radio follow the setup. NULL stops it.
void radio_apply(const radio_setup *s);
bool radio_state(const char *id, char *out, size_t size); // JSON
void radio_report(char *out, size_t size);

// The port calls these from its audio loop, every 20 ms.
void radio_heard(const int16_t pcm[FRAME_SAMPLES]);
void radio_to_play(int16_t pcm[FRAME_SAMPLES]);

// ---- setup.c: the link that tells which radio to run

void setup_start(const identity *id);

// ---- port_board.c or port_sim.c: the hardware

// port_init releases PTT. Call it before anything else.
void port_init(void);
void port_start(void);
void port_configure(const radio_setup *s);
bool port_ok(void);
bool port_squelch(void); // open
// port_key allows transmitting for a moment. It must be repeated, so that PTT
// falls by itself when the program stops.
void port_key(void);
void port_release(void);
bool port_ptt(void);
void port_describe(char *out, size_t size);
extern const char port_name[];

void console_start(void);
