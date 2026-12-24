// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The node's own link, as internal/node/manager.go. It tells which radio to
// run, and reports the node's state.
#include <string.h>
#include <time.h>

#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "node.h"

static const char TAG[] = "setup";

#define STATE_MS 2000
#define WATCH_MS 200
#define WATCH_FOR_MS 5000
#define CLOCK_MS (24 * 3600 * 1000LL)
#define MAX_RADIOS 4
#define MAX_AT_ONCE 16 // messages, before the other tasks get their turn

static const identity *me;

// One radio of the setup. problem says why it cannot run.
static struct {
    char id[64];
    const char *problem;
} radios[MAX_RADIOS];
static int radio_count;

static bool number(const char *settings, const char *field, int *out) {
    bool ok;
    uint64_t v = lfm_json_u64(lfm_json_get(settings, field), &ok);
    *out = ok && v <= 100 ? (int)v : 0;
    return ok && v <= 100;
}

// read_setup follows Validate in internal/radio/settings.go. Settings that are
// not valid must never lead to a radio that can transmit.
static const char *read_setup(const char *json, radio_setup *s) {
    const char *set = lfm_json_get(json, "settings");
    // Cleared whole, because radio_apply compares every byte.
    memset(s, 0, sizeof *s);
    if (lfm_json_string(lfm_json_get(json, "id"), s->id, sizeof s->id) <= 0) return "the setup cannot be read";
    if (lfm_json_string(lfm_json_get(set, "profile"), s->profile, sizeof s->profile) < 0) return "the setup cannot be read";
    // The control node does not know this board yet, so it goes under one of the
    // names that it knows for a card with one radio and no channel lines.
    if (strcmp(s->profile, "cm119-allstar") && strcmp(s->profile, "rim-lite") && strcmp(s->profile, CARD_ID)) return "unknown kind of radio interface";
    if (lfm_json_string(lfm_json_get(set, "card"), s->card, sizeof s->card) < 0 || strcmp(s->card, CARD_ID)) return "there is no such card on this node";
    if (!number(set, "rxLevel", &s->rx_level) || !number(set, "txLevel", &s->tx_level)) return "a level must be from 0 to 100";
    s->rx_boost = lfm_json_true(lfm_json_get(set, "rxBoost"));
    s->squelch_high = lfm_json_true(lfm_json_get(set, "squelchHigh"));
    s->duplex = lfm_json_true(lfm_json_get(set, "duplex"));
    uint64_t limit = lfm_json_u64(lfm_json_get(json, "talkLimit"), NULL);
    s->talk_limit = limit > 3600 ? 3600 : (int)limit;
    return NULL;
}

static void apply(const char *list) {
    static radio_setup s, chosen;
    int usable = 0;
    radio_count = 0;
    for (const char *r; radio_count < MAX_RADIOS && (r = lfm_json_item(list, radio_count)); radio_count++) {
        radios[radio_count].problem = read_setup(r, &s);
        strcpy(radios[radio_count].id, s.id);
        if (!radios[radio_count].problem && usable++ == 0) chosen = s;
    }
    if (usable > 1)
        for (int i = 0; i < radio_count; i++)
            if (!radios[i].problem) radios[i].problem = "two radios are set to use this card";
    for (int i = 0; i < radio_count; i++)
        if (radios[i].problem) ESP_LOGE(TAG, "a radio cannot run: %s", radios[i].problem);
    radio_apply(usable == 1 ? &chosen : NULL);
}

static size_t add(char *out, size_t n, size_t size, const char *format, ...) __attribute__((format(printf, 4, 5)));
static size_t add(char *out, size_t n, size_t size, const char *format, ...) {
    va_list a;
    va_start(a, format);
    int k = vsnprintf(out + n, size - n, format, a);
    va_end(a);
    return k < 0 || (size_t)k >= size - n ? size - 1 : n + (size_t)k;
}

static void send_state(websocket *w, bool report) {
    static char b[3500], text[1100], quoted[1400];
    char one[300];
    size_t n = add(b, 0, sizeof b, "{\"version\":\"%s\",\"computer\":\"ESP32-S3\",\"cards\":[{\"id\":\"" CARD_ID "\",\"name\":\"%s\"%s}],\"radios\":[",
                   LFM_VERSION, port_name, port_ok() ? "" : ",\"problem\":\"the audio codec does not answer\"");
    const char *comma = "";
    for (int i = 0; i < radio_count; i++) {
        if (radios[i].problem) {
            char id[140];
            if (lfm_json_quote(radios[i].id, id, sizeof id) < 0) continue;
            n = add(b, n, sizeof b, "%s{\"id\":%s,\"deviceOk\":false,\"squelch\":false,\"level\":-96,\"peak\":-96,\"transmitting\":false,\"problem\":\"%s\"}", comma, id, radios[i].problem);
        } else if (radio_state(radios[i].id, one, sizeof one)) {
            n = add(b, n, sizeof b, "%s%s", comma, one);
        } else {
            continue;
        }
        comma = ",";
    }
    n = add(b, n, sizeof b, "]");
    if (report) {
        char when[32];
        time_t t = time(NULL);
        strftime(when, sizeof when, "%Y-%m-%dT%H:%M:%SZ", gmtime(&t));
        int k = snprintf(text, sizeof text, "LFMconnect radio node report, %s\nversion %s, ESP32-S3, started %lld s ago\nmemory: %u bytes free, %u at the lowest\n\nradio\n",
                         when, LFM_VERSION, (long long)(now_ms() / 1000), (unsigned)esp_get_free_heap_size(), (unsigned)esp_get_minimum_free_heap_size());
        radio_report(text + k, sizeof text - (size_t)k);
        if (lfm_json_quote(text, quoted, sizeof quoted) > 0) n = add(b, n, sizeof b, ",\"report\":%s", quoted);
    }
    n = add(b, n, sizeof b, "}");
    if (n < sizeof b - 1) ws_send(w, WS_TEXT, b, n);
}

// run returns false if it could not sign in.
static bool run(websocket *w) {
    static uint8_t msg[WS_MAX + 1];
    if (!ws_open(w, me, "/v1/setup")) return false;
    clock_keep(); // the certificate was good at this time
    ESP_LOGI(TAG, "connected to the control node");
    int64_t sent = 0, watched = -WATCH_FOR_MS;
    bool now = true, report = false;
    for (;;) {
        size_t n;
        int kind = WS_OTHER;
        for (int left = MAX_AT_ONCE; left && (kind = ws_read(w, msg, &n)) > 0; left--) {
            if (kind != WS_TEXT) continue;
            const char *text = (const char *)msg, *list = lfm_json_get(text, "radios");
            if (list && *list == '[') apply(list);
            if (lfm_json_true(lfm_json_get(text, "watch"))) watched = now_ms();
            report = report || lfm_json_true(lfm_json_get(text, "report"));
            now = true;
        }
        if (kind == WS_LOST) return true;
        if (now || now_ms() - sent >= (now_ms() - watched < WATCH_FOR_MS ? WATCH_MS : STATE_MS)) {
            sent = now_ms();
            send_state(w, report);
            now = report = false;
        }
        if (!ws_pump(w)) return true;
        vTaskDelay(pdMS_TO_TICKS(20));
    }
}

static void setup_task(void *arg) {
    static websocket w;
    backoff again = {0};
    int64_t ask_at = 0;
    bool have_clock = false;
    for (;;) {
        net_wait(-1);
        backoff_start(&again);
        // The board has no clock of its own that runs without power, and the
        // certificates need one.
        if (now_ms() >= ask_at && clock_from_control(me)) {
            ask_at = now_ms() + CLOCK_MS;
            have_clock = true;
        }
        if (have_clock) {
            if (!run(&w)) ask_at = 0; // the time may be what was wrong
            ws_close(&w);
        }
        ESP_LOGW(TAG, "not connected to the control node");
        backoff_wait(&again);
    }
}

void setup_start(const identity *id) {
    me = id;
    BaseType_t ok = xTaskCreatePinnedToCore(setup_task, "setup", 14000, NULL, 5, NULL, 0);
    assert(ok == pdPASS);
}
