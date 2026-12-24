// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <string.h>
#include <sys/time.h>
#include <time.h>

#include "node.h"
#include "nvs.h"
#include "nvs_flash.h"

static const char TAG[] = "identity";

#define DAY 86400

void identity_init(void) {
    esp_err_t e = nvs_flash_init();
    if (e == ESP_ERR_NVS_NO_FREE_PAGES || e == ESP_ERR_NVS_NEW_VERSION_FOUND) {
        ESP_ERROR_CHECK(nvs_flash_erase());
        e = nvs_flash_init();
    }
    ESP_ERROR_CHECK(e);
}

static nvs_handle_t open_store(void) {
    nvs_handle_t h;
    ESP_ERROR_CHECK(nvs_open("lfm", NVS_READWRITE, &h));
    return h;
}

bool identity_load(identity *id) {
    nvs_handle_t h = open_store();
    size_t n = sizeof *id;
    bool ok = nvs_get_blob(h, "identity", id, &n) == ESP_OK && n == sizeof *id;
    nvs_close(h);
    return ok;
}

// NVS writes the new value before it forgets the old one, so a power cut leaves
// one of them.
bool identity_save(const identity *id) {
    nvs_handle_t h = open_store();
    bool ok = nvs_set_blob(h, "identity", id, sizeof *id) == ESP_OK && nvs_commit(h) == ESP_OK;
    nvs_close(h);
    return ok;
}

void identity_forget(void) {
    // Deleting the values would only mark them as deleted, and leave the key
    // readable in the flash memory.
    ESP_ERROR_CHECK(nvs_flash_erase());
}

static int64_t seen_time(nvs_handle_t h) {
    int64_t seen = 0;
    (void)nvs_get_i64(h, "clock", &seen); // missing on a new board
    return seen;
}

bool clock_set(int64_t unix_time) {
    nvs_handle_t h = open_store();
    int64_t seen = seen_time(h);
    nvs_close(h);
    bool ok = unix_time >= LFM_BUILD_TIME - DAY && unix_time >= seen - DAY;
    if (ok) {
        struct timeval tv = {.tv_sec = (time_t)unix_time};
        settimeofday(&tv, NULL);
    } else {
        ESP_LOGE(TAG, "the control node's clock is wrong: %lld", (long long)unix_time);
    }
    return ok;
}

void clock_keep(void) {
    nvs_handle_t h = open_store();
    int64_t now = time(NULL);
    // Once a day is enough, and saves the flash memory.
    if (now > seen_time(h) + DAY && nvs_set_i64(h, "clock", now) == ESP_OK) (void)nvs_commit(h);
    nvs_close(h);
}
