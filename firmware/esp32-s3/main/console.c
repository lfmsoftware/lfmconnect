// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Commands over the USB cable, for the bench.
#include <string.h>

#include "esp_system.h"
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "node.h"
#if CONFIG_ESP_CONSOLE_USB_SERIAL_JTAG
#include "driver/usb_serial_jtag.h"
#else
#include "driver/uart.h"
#endif

static int read_byte(void) {
    uint8_t c;
#if CONFIG_ESP_CONSOLE_USB_SERIAL_JTAG
    return usb_serial_jtag_read_bytes(&c, 1, portMAX_DELAY) == 1 ? c : -1;
#else
    return uart_read_bytes(CONFIG_ESP_CONSOLE_UART_NUM, &c, 1, portMAX_DELAY) == 1 ? c : -1;
#endif
}

static void help(void) {
    printf("Commands:\n"
           "  enrol CODE    join a cluster with an enrolment code\n"
           "  status        how the node is doing\n"
           "  forget        forget the cluster\n"
#if CONFIG_LFM_FAULTS
           "  fault crash   stop the program with an error; PTT must fall\n"
           "  fault hang    stop both processors in an endless loop; PTT must fall\n"
#endif
           );
}

static void status(void) {
    static char b[1000];
    identity *id = malloc(sizeof *id);
    bool enrolled = id && identity_load(id);
    printf("version %s, %s, network %s, card %s\n", LFM_VERSION, enrolled ? "enrolled" : "not enrolled", net_wait(0) ? "connected" : "down", port_ok() ? "ok" : "missing");
    free(id);
    if (enrolled) {
        radio_report(b, sizeof b);
        fputs(b, stdout);
    }
    printf("memory: %u bytes free, %u at the lowest\n", (unsigned)esp_get_free_heap_size(), (unsigned)esp_get_minimum_free_heap_size());
#if CONFIG_FREERTOS_GENERATE_RUN_TIME_STATS
    // Two readings a few seconds apart show the load at the moment.
    configRUN_TIME_COUNTER_TYPE before[2], after[2];
    for (int i = 0; i < 2; i++) before[i] = ulTaskGetIdleRunTimeCounterForCore(i);
    int64_t t = esp_timer_get_time();
    vTaskDelay(pdMS_TO_TICKS(3000));
    for (int i = 0; i < 2; i++) after[i] = ulTaskGetIdleRunTimeCounterForCore(i);
    t = esp_timer_get_time() - t;
    printf("processor load over 3 s: %d %% and %d %%\n", (int)(100 - (int64_t)(after[0] - before[0]) * 100 / t), (int)(100 - (int64_t)(after[1] - before[1]) * 100 / t));
#endif
}

#if CONFIG_LFM_FAULTS
static void hang(void *arg) {
    portDISABLE_INTERRUPTS();
    for (;;) {}
}
#endif

static void run(char *line) {
    static char problem[200];
    if (!strncmp(line, "enrol ", 6)) {
        if (!net_wait(15000)) {
            printf("There is no network.\n");
        } else if (enrol(line + 6, problem, sizeof problem)) {
            printf("Enrolled. Starting again.\n");
            vTaskDelay(pdMS_TO_TICKS(200));
            esp_restart();
        } else {
            printf("Not enrolled: %s\n", problem);
        }
    } else if (!strcmp(line, "status")) {
        status();
    } else if (!strcmp(line, "forget")) {
        identity_forget();
        esp_restart();
#if CONFIG_LFM_FAULTS
    } else if (!strcmp(line, "fault crash")) {
        abort();
    } else if (!strcmp(line, "fault hang")) {
        printf("Hanging. The watchdog starts the board again in about a second.\n");
        vTaskDelay(pdMS_TO_TICKS(100));
        // The other processor first.
        xTaskCreatePinnedToCore(hang, "hang", 2048, NULL, configMAX_PRIORITIES - 1, NULL, 1 - xPortGetCoreID());
        hang(NULL);
#endif
    } else {
        help();
    }
}

static void console_task(void *arg) {
    static char line[900];
    size_t n = 0;
    int c = 0;
    for (;;) {
        int before = c;
        c = read_byte();
        if (c == '\n' && before == '\r') continue; // one Enter, not two
        if (c == '\r' || c == '\n') {
            line[n] = 0;
            n = 0;
            printf("\n");
            run(line);
            memset(line, 0, sizeof line); // an enrolment code is secret
        } else if (c >= ' ' && n < sizeof line - 1) {
            line[n++] = (char)c;
        } else if ((c == 8 || c == 127) && n) {
            n--;
        }
    }
}

void console_start(void) {
#if CONFIG_ESP_CONSOLE_USB_SERIAL_JTAG
    usb_serial_jtag_driver_config_t c = USB_SERIAL_JTAG_DRIVER_CONFIG_DEFAULT();
    c.rx_buffer_size = 1024;
    ESP_ERROR_CHECK(usb_serial_jtag_driver_install(&c));
#else
    ESP_ERROR_CHECK(uart_driver_install(CONFIG_ESP_CONSOLE_UART_NUM, 1024, 0, 0, NULL, 0));
#endif
    BaseType_t ok = xTaskCreatePinnedToCore(console_task, "console", 12000, NULL, 3, NULL, 0);
    assert(ok == pdPASS);
}
