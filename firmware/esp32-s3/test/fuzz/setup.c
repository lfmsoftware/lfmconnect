// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The settings of the radios, which the control node sends.
#include "no_net.h"
#include "../../main/setup.c"

const char port_name[] = "test";
int64_t esp_timer_get_time(void) { return 5; }
bool port_ok(void) { return false; }
bool clock_from_control(const identity *id) { return false; }
void clock_keep(void) {}

void radio_apply(const radio_setup *s) {
    if (!s) return;
    assert(strlen(s->id) < sizeof s->id && !strcmp(s->card, CARD_ID));
    assert(s->rx_level >= 0 && s->rx_level <= 100 && s->tx_level >= 0 && s->tx_level <= 100);
    assert(s->talk_limit >= 0 && s->talk_limit <= 3600);
}
bool radio_state(const char *id, char *out, size_t size) {
    char quoted[2 * sizeof((radio_setup *)0)->id + 3];
    if (lfm_json_quote(id, quoted, sizeof quoted) < 0) return false;
    return snprintf(out, size, "{\"id\":%s}", quoted) < (int)size;
}
void radio_report(char *out, size_t size) {
    memset(out, 'x', size);
    out[size - 1] = 0;
}

int LLVMFuzzerTestOneInput(const uint8_t *in, size_t n) {
    static websocket w;
    if (n > WS_MAX) n = WS_MAX;
    char *text = malloc(n + 1);
    memcpy(text, in, n);
    text[n] = 0;
    const char *list = lfm_json_get(text, "radios");
    if (list && *list == '[') apply(list);
    send_state(&w, true);
    free(text);
    return 0;
}
