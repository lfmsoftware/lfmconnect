// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// LFMconnect radio node for the ESP32-S3: the bench prototype.
#include "bootloader_random.h"
#include "freertos/FreeRTOS.h"
#include "node.h"

static const char TAG[] = "main";

void app_main(void) {
    static identity id;
    port_init(); // first of all, so that nothing is transmitted
    // The chip promises true random numbers only while Wi-Fi, Bluetooth or this
    // noise source is on. It stays on, because every connection needs them. It
    // must be off to use Wi-Fi, Bluetooth or the analog inputs.
    bootloader_random_enable();
    ESP_LOGI(TAG, "LFMconnect radio node %s. © 2026 Kauto Huopio OH2LFM. Free software with no warranty, under the GNU GPL.", LFM_VERSION);
    identity_init();
    net_start();
    console_start();
    if (!identity_load(&id)) {
        ESP_LOGW(TAG, "this radio node is not enrolled yet; type: enrol CODE");
        return;
    }
    radio_start(&id);
    setup_start(&id);
}
