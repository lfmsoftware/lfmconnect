// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// A radio made of software, for the emulator. A real build never contains it,
// so that a test setting cannot key a real radio.
//
// The radio receives a call one second after each transmission: a tone of 1 kHz
// for two seconds. At the end of each transmission it logs what it was sent.
#include <math.h>
#include <stdatomic.h>
#include <string.h>

#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "node.h"

static const char TAG[] = "sim";
const char port_name[] = "ESP32-S3 simulated interface";

#define KEY_US 60000

static _Atomic int64_t keyed_until;
static volatile bool open_squelch;

void port_init(void) {}
void port_configure(const radio_setup *s) {
    ESP_LOGI(TAG, "levels %d and %d, boost %d, squelch high %d, duplex %d", s->rx_level, s->tx_level, s->rx_boost, s->squelch_high, s->duplex);
}
bool port_ok(void) { return true; }
bool port_squelch(void) { return open_squelch; }
void port_key(void) { keyed_until = esp_timer_get_time() + KEY_US; }
void port_release(void) { keyed_until = 0; }
bool port_ptt(void) { return esp_timer_get_time() < keyed_until; }
void port_describe(char *out, size_t size) { snprintf(out, size, "simulated"); }

static void audio_task(void *arg) {
    static int16_t in[FRAME_SAMPLES], out[FRAME_SAMPLES];
    TickType_t woke = xTaskGetTickCount();
    bool was = false;
    int frames = 0, phase = 0;
    double sum = 0;
    int64_t call_at = 0;
    for (;;) {
        vTaskDelayUntil(&woke, pdMS_TO_TICKS(20));
        bool on = port_ptt();
        int64_t now = now_ms();
        if (was && !on) {
            ESP_LOGI(TAG, "was sent %d frames with sound, loudness %d", frames, frames ? (int)sqrt(sum / (frames * FRAME_SAMPLES)) : 0);
            frames = 0, sum = 0;
            call_at = now + 1000;
        }
        was = on;
        open_squelch = !on && call_at && now >= call_at && now < call_at + 2000;
        for (int i = 0; i < FRAME_SAMPLES; i++) in[i] = open_squelch ? (int16_t)(9830 * sinf(2 * (float)M_PI * (float)(phase++ % 16) / 16)) : 0;
        radio_heard(in);
        radio_to_play(out);
        double e = 0;
        for (int i = 0; i < FRAME_SAMPLES; i++) e += (double)out[i] * out[i];
        if (on && e > 0) frames++, sum += e;
    }
}

void port_start(void) { xTaskCreatePinnedToCore(audio_task, "audio", 4096, NULL, 20, NULL, 1); }
