// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The radio and its link, as internal/node/agent.go and media.go.
//
// Three tasks work here. The port's audio loop is paced by the audio codec. The
// guard applies the keyer's rules every 10 ms and never waits for the network
// or the codec. The link task does the rest: messages, UDP and Opus.
#include <errno.h>
#include <fcntl.h>
#include <math.h>
#include <string.h>
#include <sys/socket.h>
#include <time.h>
#include <unistd.h>

#include "freertos/FreeRTOS.h"
#include "freertos/queue.h"
#include "freertos/semphr.h"
#include "freertos/task.h"
#include "node.h"
#include "opus.h"
#include "wolfssl/wolfcrypt/settings.h"
#include "wolfssl/ssl.h"
#include "wolfssl/wolfcrypt/chacha20_poly1305.h"

static const char TAG[] = "radio";

#define GUARD_MS 10
#define AFTER_TX_MS 150       // the squelch of a one-way radio may open for a moment
#define KEYED_MS 100          // between ticks over UDP while transmitting
#define PROBE_MS 500          // the same while nothing comes back
#define NEW_SOCKET_MS 10000
#define LIMIT_MARGIN_S 2
#define VOICE_BITRATE 32000
#define COMPLEXITY 5
#define QUEUE_FRAMES 12
#define LEAD_FRAMES 3
#define SILENCE_DB (-96.0f)
#define LINK_STACK 48000
#define MAX_AT_ONCE 16        // messages, so that a flood cannot keep the processor

typedef struct {
    uint64_t call;
    int16_t pcm[FRAME_SAMPLES];
} heard_frame;

typedef struct {
    bool receiving, transmitting, device_ok;
} status;

static const identity *me;
static QueueHandle_t heard, to_play;
static SemaphoreHandle_t lock; // for everything in the next block

static lfm_keyer keyer;
static status now_is;
static uint64_t call;        // numbers the calls that the radio receives
static uint64_t cut;         // a spurt that was cut for transmitting too long, to be told
static int64_t released_at;
static float level = SILENCE_DB, peak = SILENCE_DB;
static radio_setup wanted;
static bool want_radio;
static unsigned generation;  // changes with wanted

// For the report and the console.
static struct {
    unsigned keyed, calls, links, udp_ups, late, lost, dropped;
    int64_t encode_max, decode_max, encode_sum, decode_sum;
    unsigned encoded, decoded;
} count;

static void take(void) { xSemaphoreTake(lock, portMAX_DELAY); }
static void give(void) { xSemaphoreGive(lock); }

// ---- The guard

static const char *const why_text[] = {
    "", "released", "link lost", "time-out timer", "no fresh heartbeat from the control node",
    "the interface card stopped answering", "the interface card was lost", "on the air for too long in all",
};

// follow makes the transmitter do what the keyer says. Call it under the lock.
static void follow(int64_t now) {
    static bool was;
    bool on = lfm_keyed(&keyer);
    if (on) port_key();
    else port_release();
    if (on && !was) {
        count.keyed++;
        ESP_LOGI(TAG, "transmitting");
    }
    if (!on && was) {
        released_at = now;
        ESP_LOGI(TAG, "stopped transmitting: %s", why_text[keyer.why]);
    }
    was = on;
    status s = {.transmitting = port_ptt(), .device_ok = port_ok()};
    s.receiving = port_squelch() && s.device_ok && (wanted.duplex || (!s.transmitting && now - released_at > AFTER_TX_MS));
    if (s.receiving && !now_is.receiving) {
        call++;
        count.calls++;
    }
    now_is = s;
}

static void guard_task(void *arg) {
    TickType_t woke = xTaskGetTickCount();
    for (;;) {
        take();
        int64_t now = now_ms();
        uint64_t spurt = lfm_keyer_check(&keyer, port_ok(), now);
        if (spurt) cut = spurt;
        follow(now);
        give();
        vTaskDelayUntil(&woke, pdMS_TO_TICKS(GUARD_MS));
    }
}

static uint64_t next_tick(void) {
    take();
    uint64_t t = lfm_keyer_tick(&keyer, now_ms());
    give();
    return t;
}

static void beat(uint64_t tick, uint64_t spurt, uint64_t n) {
    take();
    int64_t now = now_ms();
    lfm_keyer_beat(&keyer, tick, spurt, n, port_ok(), now);
    follow(now);
    give();
}

static void drop(void) {
    take();
    int64_t now = now_ms();
    lfm_keyer_drop(&keyer, now);
    follow(now);
    give();
}

static uint64_t transmitting(void) {
    take();
    uint64_t s = keyer.spurt;
    give();
    return s;
}

// ---- Audio, called by the port

static float db(float x) { return x > 0 ? fmaxf(SILENCE_DB, roundf(200 * log10f(x)) / 10) : SILENCE_DB; }

void radio_heard(const int16_t pcm[FRAME_SAMPLES]) {
    static float sum, most;
    static int frames;
    static heard_frame f;
    for (int i = 0; i < FRAME_SAMPLES; i++) {
        float x = (float)pcm[i] / 32768;
        sum += x * x;
        most = fmaxf(most, fabsf(x));
    }
    bool whole = ++frames == 10;
    float l = whole ? db(sqrtf(sum / (10 * FRAME_SAMPLES))) : 0, p = whole ? db(most) : 0;
    take();
    lfm_keyer_frame(&keyer, now_ms());
    if (whole) level = l, peak = p;
    f.call = now_is.receiving ? call : 0;
    give();
    if (whole) sum = most = 0, frames = 0;
    if (!f.call) return;
    memcpy(f.pcm, pcm, sizeof f.pcm);
    if (xQueueSend(heard, &f, 0) != pdTRUE) count.late++;
}

// radio_to_play collects a few frames before it starts, so that small delays on
// the network are not heard.
void radio_to_play(int16_t pcm[FRAME_SAMPLES]) {
    static bool playing;
    static int waited;
    if (!port_ptt()) {
        playing = false, waited = 0;
        xQueueReset(to_play);
    } else if (!playing && uxQueueMessagesWaiting(to_play)) {
        waited++;
        playing = uxQueueMessagesWaiting(to_play) >= LEAD_FRAMES || waited > LEAD_FRAMES;
    }
    if (playing && xQueueReceive(to_play, pcm, 0) == pdTRUE) return;
    if (playing) playing = false, waited = 0;
    memset(pcm, 0, FRAME_SAMPLES * sizeof pcm[0]);
}

// ---- UDP, as internal/link/udp.go

static struct {
    bool offered, is_heard, up;
    int fd;
    uint16_t port;
    uint8_t id[8], out[32], in[32];
    uint64_t sent;
    lfm_window window;
    int64_t heard, opened, ticked;
} path;

static bool path_hears(int64_t now) { return now - path.heard < LFM_PATH_TIMEOUT_MS; }
static bool path_up(int64_t now) { return path.offered && path_hears(now) && path.is_heard; }

static void path_offer(const char *media) {
    bool ok;
    uint64_t port = lfm_json_u64(lfm_json_get(media, "port"), &ok);
    if (path.offered || !ok || port < 1 || port > 65535 ||
        lfm_json_bytes(lfm_json_get(media, "id"), path.id, 8) != 8 ||
        lfm_json_bytes(lfm_json_get(media, "toControl"), path.out, 32) != 32 ||
        lfm_json_bytes(lfm_json_get(media, "toNode"), path.in, 32) != 32) return;
    path.port = (uint16_t)port;
    path.opened = -NEW_SOCKET_MS;
    path.ticked = -PROBE_MS;
    path.offered = true;
}

// path_open opens a socket to the computer that the WebSocket goes to.
static void path_open(int ws_fd) {
    struct sockaddr_storage to;
    socklen_t n = sizeof to;
    if (path.fd >= 0) close(path.fd);
    path.fd = -1;
    if (getpeername(ws_fd, (struct sockaddr *)&to, &n)) return;
    if (to.ss_family == AF_INET6) ((struct sockaddr_in6 *)&to)->sin6_port = htons(path.port);
    else ((struct sockaddr_in *)&to)->sin_port = htons(path.port);
    int fd = socket(to.ss_family, SOCK_DGRAM, 0);
    if (fd < 0) return;
    fcntl(fd, F_SETFL, O_NONBLOCK);
    if (connect(fd, (struct sockaddr *)&to, n)) close(fd);
    else path.fd = fd;
}

static bool path_send(lfm_packet *p) {
    static uint8_t body[LFM_MAX_DATAGRAM], b[LFM_MAX_DATAGRAM + 33];
    if (path.fd < 0) return false;
    p->hears = path_hears(now_ms());
    int n = lfm_packet_encode(p, body, sizeof body);
    if (n < 0) {
        lfm_packet alone = *p;
        alone.earlier_len = 0;
        n = lfm_packet_encode(&alone, body, sizeof body);
    }
    if (n < 0) return false;
    uint8_t nonce[12] = {0};
    path.sent++; // a counter is never used twice with the same key
    b[0] = LFM_PACKET_MARK;
    memcpy(b + 1, path.id, 8);
    for (int i = 0; i < 8; i++) nonce[4 + i] = b[9 + i] = (uint8_t)(path.sent >> (56 - 8 * i));
    if (wc_ChaCha20Poly1305_Encrypt(path.out, nonce, b, 17, body, (word32)n, b + 17, b + 17 + n)) return false;
    return send(path.fd, b, (size_t)n + 33, 0) == n + 33;
}

// path_unseal checks and decrypts a packet. p points into out.
static bool path_unseal(const uint8_t *b, size_t n, uint8_t *out, lfm_packet *p) {
    if (n < 34 || b[0] != LFM_PACKET_MARK || memcmp(b + 1, path.id, 8)) return false;
    uint8_t nonce[12] = {0};
    uint64_t counter = 0;
    memcpy(nonce + 4, b + 9, 8);
    for (int i = 0; i < 8; i++) counter = counter << 8 | b[9 + i];
    if (wc_ChaCha20Poly1305_Decrypt(path.in, nonce, b, 17, b + 17, (word32)n - 33, b + n - 16, out)) return false;
    bool newest;
    if (!lfm_window_accept(&path.window, counter, &newest) || !lfm_packet_decode(out, n - 33, p)) return false;
    path.heard = now_ms();
    if (newest) path.is_heard = p->hears;
    return true;
}

// ---- Speech

static OpusEncoder *encoder;
static OpusDecoder *decoder;
static lfm_framer framer;
static lfm_sorter sorter;
static uint64_t decoding; // the spurt that the decoder is at

// play decodes a packet for the radio. n of 0 stands for one that was lost, which
// is covered up. Whoever talks makes the packets, so one that is too short to
// play, or too long for the queue, is dropped before it costs any time.
static void play(const uint8_t *opus, size_t n) {
    static int16_t pcm[FRAME_SAMPLES * 6]; // the longest Opus packet, 120 ms
    int length = n ? opus_packet_get_nb_samples(opus, (opus_int32)n, SAMPLE_RATE) : FRAME_SAMPLES;
    if (length < FRAME_SAMPLES || (UBaseType_t)(length / FRAME_SAMPLES) > uxQueueSpacesAvailable(to_play)) {
        count.dropped++;
        return;
    }
    int64_t t = esp_timer_get_time();
    int samples = opus_decode(decoder, n ? opus : NULL, (opus_int32)n, pcm, n ? FRAME_SAMPLES * 6 : FRAME_SAMPLES, 0);
    t = esp_timer_get_time() - t;
    count.decoded++;
    count.decode_sum += t;
    if (t > count.decode_max) count.decode_max = t;
    if (!n) count.lost++;
    for (int i = 0; i + FRAME_SAMPLES <= samples; i += FRAME_SAMPLES)
        (void)xQueueSend(to_play, pcm + i, 0); // late audio would be useless
}

static void start_decoding(uint64_t spurt) {
    if (spurt == decoding) return;
    decoding = spurt;
    opus_decoder_ctl(decoder, OPUS_RESET_STATE);
}

static void play_sorted(void) {
    static uint8_t opus[LFM_MAX_OPUS];
    size_t n;
    lfm_pop r;
    while ((r = lfm_sorter_pop(&sorter, now_ms(), opus, &n)) != LFM_NOTHING)
        if (sorter.spurt == transmitting()) play(opus, n);
}

static void got_packet(const lfm_packet *p) {
    if (p->beat) beat(p->tick, p->spurt, p->beat);
    if (!p->has_audio || !p->spurt || p->spurt != transmitting()) return;
    start_decoding(p->spurt);
    lfm_sorter_push(&sorter, p);
    play_sorted();
}

static void send_speech(websocket *w, const heard_frame *f) {
    static uint8_t opus[LFM_MAX_OPUS], b[LFM_MAX_DATAGRAM + 1];
    int64_t t = esp_timer_get_time();
    int n = opus_encode(encoder, f->pcm, FRAME_SAMPLES, opus, sizeof opus);
    t = esp_timer_get_time() - t;
    count.encoded++;
    count.encode_sum += t;
    if (t > count.encode_max) count.encode_max = t;
    if (n < 0) n = 0;
    if (!path.offered) {
        // A control node from before UDP: 8 bytes of talk spurt, which is 0.
        if (!n) return;
        memset(b, 0, 8);
        memcpy(b + 8, opus, (size_t)n);
        ws_send(w, WS_BINARY, b, (size_t)n + 8);
        return;
    }
    lfm_packet p;
    if (!lfm_framer_next(&framer, f->call, opus, (size_t)n, &p)) return;
    if (path_up(now_ms()) && path_send(&p)) return;
    b[0] = LFM_PACKET_MARK;
    p.hears = false;
    int size = lfm_packet_encode(&p, b + 1, sizeof b - 1);
    if (size > 0) ws_send(w, WS_BINARY, b, (size_t)size + 1);
}

// ---- The link

static void send_text(websocket *w, const char *format, ...) __attribute__((format(printf, 2, 3)));
static void send_text(websocket *w, const char *format, ...) {
    static char b[500];
    va_list a;
    va_start(a, format);
    int n = vsnprintf(b, sizeof b, format, a);
    va_end(a);
    if (n > 0 && n < (int)sizeof b) ws_send(w, WS_TEXT, b, (size_t)n);
}

static const char *yes(bool b) { return b ? "true" : "false"; }

static void got_message(int kind, const uint8_t *b, size_t n) {
    if (kind == WS_BINARY && n && b[0] == LFM_PACKET_MARK) {
        lfm_packet p;
        if (path.offered && lfm_packet_decode(b + 1, n - 1, &p)) got_packet(&p);
        return;
    }
    if (kind == WS_BINARY) {
        uint64_t spurt = 0;
        for (size_t i = 0; i < 8 && n > 8; i++) spurt = spurt << 8 | b[i];
        if (!spurt || spurt != transmitting()) return;
        start_decoding(spurt);
        play(b + 8, n - 8);
        return;
    }
    const char *text = (const char *)b, *v;
    if ((v = lfm_json_get(text, "beat"))) {
        bool ok, ok2;
        uint64_t tick = lfm_json_u64(lfm_json_get(v, "tick"), &ok), spurt = lfm_json_u64(lfm_json_get(v, "spurt"), &ok2);
        if (ok && ok2) beat(tick, spurt, lfm_json_u64(lfm_json_get(v, "n"), NULL));
    } else if ((v = lfm_json_get(text, "media"))) {
        path_offer(v);
    } else if ((v = lfm_json_get(text, "setChannel")) && lfm_json_u64(v, NULL) != 1) {
        ESP_LOGW(TAG, "this radio interface cannot change channel");
    }
}

static bool still(unsigned g) {
    take();
    bool same = g == generation;
    give();
    return same;
}

static void run_link(websocket *w, const radio_setup *set, int max_tx, unsigned gen) {
    static uint8_t msg[WS_MAX + 1], plain[2048];
    static uint8_t datagram[2048];
    static heard_frame f;
    char url[220], id[200];
    // The IDs that the control node makes need no escaping in an address.
    size_t k = 0;
    for (const char *p = set->id; *p && k + 4 < sizeof id; p++) {
        bool plain_char = (*p >= 'a' && *p <= 'z') || (*p >= 'A' && *p <= 'Z') || (*p >= '0' && *p <= '9') || strchr("-_.~", *p);
        k += (size_t)snprintf(id + k, sizeof id - k, plain_char ? "%c" : "%%%02X", (unsigned char)*p);
    }
    id[k] = 0;
    snprintf(url, sizeof url, "/v1/node?radio=%s", id);
    if (!ws_open(w, me, url)) return;
    memset(&path, 0, sizeof path);
    path.heard = -NEW_SOCKET_MS; // never
    path.fd = -1;
    memset(&framer, 0, sizeof framer);
    memset(&sorter, 0, sizeof sorter);
    xQueueReset(heard);
    take();
    cut = 0;
    give();
    count.links++;
    ESP_LOGI(TAG, "connected to the control node");
    send_text(w, "{\"hello\":{\"version\":\"%s\",\"capabilities\":{\"driver\":\"" CARD_ID "\",\"fullDuplex\":%s,\"cos\":true,"
                 "\"ctcss\":false,\"channels\":1,\"channelReadback\":false},\"maxTx\":%d,\"udp\":true}}",
              LFM_VERSION, yes(set->duplex), max_tx);
    int64_t ticked = -LFM_RELAXED_MS, told = -1000, last_word = now_ms();
    status sent = {0};
    while (still(gen)) {
        fd_set fds;
        FD_ZERO(&fds);
        FD_SET(w->t.fd, &fds);
        if (path.fd >= 0) FD_SET(path.fd, &fds);
        struct timeval tv = {.tv_usec = 4000};
        select((path.fd > w->t.fd ? path.fd : w->t.fd) + 1, &fds, NULL, NULL, &tv);
        size_t n;
        int kind;
        int left = MAX_AT_ONCE;
        while ((kind = ws_read(w, msg, &n)) > 0) {
            last_word = now_ms();
            if (kind != WS_OTHER) got_message(kind, msg, n);
            if (!--left) break;
        }
        if (kind == WS_LOST) break;
        ssize_t got;
        int packets = MAX_AT_ONCE;
        while (packets && path.fd >= 0 && (got = recv(path.fd, datagram, sizeof datagram, 0)) > 0) {
            packets--;
            lfm_packet p;
            if (path_unseal(datagram, (size_t)got, plain, &p)) got_packet(&p);
        }
        if (!left || !packets) vTaskDelay(1); // let the other tasks run in a flood
        play_sorted();

        int64_t now = now_ms();
        bool up = path_up(now), keyed = transmitting() != 0;
        if (up != path.up) {
            path.up = up;
            if (up) count.udp_ups++;
            ESP_LOGI(TAG, "speech and heartbeats over UDP: %s", up ? "working" : "not working");
        }
        if (path.offered) {
            if (now - path.opened >= NEW_SOCKET_MS && now - path.heard >= NEW_SOCKET_MS) {
                path.opened = now;
                path_open(w->t.fd);
            }
            if (now - path.ticked >= (keyed ? KEYED_MS : path_hears(now) ? LFM_BEAT_MS : PROBE_MS)) {
                path.ticked = now;
                lfm_packet p = {.tick = next_tick()};
                path_send(&p);
            }
        }
        if (now - ticked >= (up && !keyed ? LFM_RELAXED_MS : LFM_BEAT_MS)) {
            ticked = now;
            send_text(w, "{\"tick\":%llu}", (unsigned long long)next_tick());
        }
        take();
        status s = now_is;
        uint64_t timed_out = cut;
        cut = 0;
        give();
        if (timed_out) send_text(w, "{\"timeout\":%llu}", (unsigned long long)timed_out);
        // The state is repeated every second, so nothing stays wrong for long.
        if (memcmp(&s, &sent, sizeof s) || now - told >= 1000) {
            sent = s;
            told = now;
            send_text(w, "{\"status\":{\"receiving\":%s,\"transmitting\":%s,\"deviceOk\":%s,\"channel\":1}}",
                      yes(s.receiving), yes(s.transmitting), yes(s.device_ok));
        }
        // One at a time, so that heartbeats never wait for a whole queue.
        if (xQueueReceive(heard, &f, 0) == pdTRUE) send_speech(w, &f);
        if (!ws_pump(w)) break;
        if (now - last_word > (up ? LFM_DEAD_BESIDE_UDP_MS : LFM_DEAD_MS)) {
            ESP_LOGW(TAG, "the control node has gone silent");
            break;
        }
    }
    drop();
    ESP_LOGW(TAG, "the link has ended");
    if (path.fd >= 0) close(path.fd);
    path.fd = -1;
    ws_close(w);
}

static void link_task(void *arg) {
    static websocket w;
    static radio_setup set;
    backoff again = {0};
    int max_tx = CONFIG_LFM_MAX_TX_S;
    for (;;) {
        take();
        bool on = want_radio;
        unsigned gen = generation;
        static unsigned applied;
        bool fresh = applied != gen;
        applied = gen;
        if (fresh) {
            set = wanted;
            max_tx = CONFIG_LFM_MAX_TX_S;
            // The radio's talk time limit can make the timer shorter, never
            // longer. The control node enforces the limit, so the timer runs a
            // little longer and acts only if the control node fails.
            if (set.talk_limit > 0 && set.talk_limit + LIMIT_MARGIN_S < max_tx) max_tx = set.talk_limit + LIMIT_MARGIN_S;
            int64_t now = now_ms();
            lfm_keyer_limit(&keyer, (int64_t)max_tx * 1000, now);
            follow(now);
        }
        give();
        if (fresh && on) port_configure(&set);
        if (!on) {
            vTaskDelay(pdMS_TO_TICKS(100));
            continue;
        }
        net_wait(-1);
        backoff_start(&again);
        run_link(&w, &set, max_tx, gen);
        if (still(gen)) backoff_wait(&again);
    }
}

void radio_start(const identity *id) {
    me = id;
    lock = xSemaphoreCreateMutex();
    heard = xQueueCreate(10, sizeof(heard_frame));
    to_play = xQueueCreate(QUEUE_FRAMES, FRAME_SAMPLES * sizeof(int16_t));
    int e;
    encoder = opus_encoder_create(SAMPLE_RATE, 1, OPUS_APPLICATION_VOIP, &e);
    decoder = opus_decoder_create(SAMPLE_RATE, 1, &e);
    assert(lock && heard && to_play && encoder && decoder);
    opus_encoder_ctl(encoder, OPUS_SET_BITRATE(VOICE_BITRATE));
    opus_encoder_ctl(encoder, OPUS_SET_COMPLEXITY(COMPLEXITY));
    lfm_keyer_init(&keyer, 1);
    port_start();
    BaseType_t ok = xTaskCreatePinnedToCore(guard_task, "guard", 4096, NULL, 22, NULL, 0);
    assert(ok == pdPASS);
    ok = xTaskCreatePinnedToCore(link_task, "link", LINK_STACK, NULL, 10, NULL, 1);
    assert(ok == pdPASS);
}

void radio_apply(const radio_setup *s) {
    static const radio_setup none;
    take();
    if (!s) s = &none;
    if (memcmp(&wanted, s, sizeof wanted)) {
        wanted = *s;
        want_radio = s != &none;
        generation++;
    }
    give();
}

bool radio_state(const char *id, char *out, size_t size) {
    char name[140];
    take();
    status s = now_is;
    float l = level, p = peak;
    bool open = port_squelch(), ours = want_radio && !strcmp(id, wanted.id);
    give();
    if (!ours || lfm_json_quote(id, name, sizeof name) < 0) return false;
    int n = snprintf(out, size, "{\"id\":%s,\"deviceOk\":%s,\"squelch\":%s,\"level\":%.1f,\"peak\":%.1f,\"transmitting\":%s}",
                     name, yes(s.device_ok), yes(open), l, p, yes(s.transmitting));
    return n > 0 && n < (int)size;
}

void radio_report(char *out, size_t size) {
    take();
    status s = now_is;
    float l = level, p = peak;
    radio_setup set = wanted;
    give();
    char port[200];
    port_describe(port, sizeof port);
    unsigned e = count.encoded ? count.encoded : 1, d = count.decoded ? count.decoded : 1;
    snprintf(out, size,
        "- receive level %d, boost %s, transmit level %d, squelch high %s, duplex %s\n"
        "- now: card ok %s, sound %.0f dB, peak %.0f dB, transmitting %s\n"
        "- %s\n"
        "- keyed %u times, %u calls received, connected %u times, UDP came up %u times\n"
        "- encoding took %lld us of 20 ms, at most %lld; decoding %lld us, at most %lld\n"
        "- %u frames came too late to send, %u lost from the network, %u dropped before the radio\n",
        set.rx_level, yes(set.rx_boost), set.tx_level, yes(set.squelch_high), yes(set.duplex),
        yes(s.device_ok), l, p, yes(s.transmitting), port, count.keyed, count.calls, count.links, count.udp_ups,
        (long long)(count.encode_sum / e), (long long)count.encode_max, (long long)(count.decode_sum / d), (long long)count.decode_max,
        count.late, count.lost, count.dropped);
}
