// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Stands in for the parts of ESP-IDF that main/ uses, so that the network and
// radio code can run on a computer under the compiler's memory checkers.
// build.sh makes a header of each name that main/ includes, which includes this.
#pragma once
#include <assert.h>
#include <pthread.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define LFM_VERSION "dev"
#define LFM_BUILD_TIME 1782000000LL // June 2026
#define CONFIG_LFM_SIMULATED 1
#define CONFIG_LFM_FAULTS 1
#define CONFIG_LFM_MAX_TX_S 6
#define CONFIG_ESP_CONSOLE_UART_NUM 0

typedef int esp_err_t;
#define ESP_OK 0
#define ESP_ERROR_CHECK(x) do { if ((x) != ESP_OK) abort(); } while (0)

int64_t esp_timer_get_time(void);
void esp_fill_random(void *b, size_t n);
uint32_t esp_random(void);
void bootloader_random_enable(void);
void esp_restart(void);
uint32_t esp_get_free_heap_size(void);
uint32_t esp_get_minimum_free_heap_size(void);

void test_log(char level, const char *tag, const char *format, ...) __attribute__((format(printf, 3, 4)));
#define ESP_LOGI(tag, ...) test_log('I', tag, __VA_ARGS__)
#define ESP_LOGW(tag, ...) test_log('W', tag, __VA_ARGS__)
#define ESP_LOGE(tag, ...) test_log('E', tag, __VA_ARGS__)

// Stored values, in files of the folder LFM_NVS.
typedef int nvs_handle_t;
enum { NVS_READWRITE = 1, ESP_ERR_NVS_NO_FREE_PAGES = 0x110d, ESP_ERR_NVS_NEW_VERSION_FOUND = 0x1110 };
esp_err_t nvs_flash_init(void);
esp_err_t nvs_flash_erase(void);
esp_err_t nvs_open(const char *space, int mode, nvs_handle_t *h);
void nvs_close(nvs_handle_t h);
esp_err_t nvs_commit(nvs_handle_t h);
esp_err_t nvs_get_blob(nvs_handle_t h, const char *key, void *out, size_t *size);
esp_err_t nvs_set_blob(nvs_handle_t h, const char *key, const void *in, size_t size);
esp_err_t nvs_get_i64(nvs_handle_t h, const char *key, int64_t *out);
esp_err_t nvs_set_i64(nvs_handle_t h, const char *key, int64_t v);

// The console is the program's own input and output.
int uart_driver_install(int port, int rx, int tx, int queue_size, void *queue, int flags);
int uart_read_bytes(int port, void *b, uint32_t n, uint32_t ticks);

// FreeRTOS on top of threads.
typedef uint32_t TickType_t;
typedef int BaseType_t;
typedef unsigned UBaseType_t;
#define portMAX_DELAY 0xffffffffu
#define pdPASS 1
#define pdTRUE 1
#define pdFALSE 0
#define pdMS_TO_TICKS(ms) ((TickType_t)(ms))
#define configMAX_PRIORITIES 25
#define portDISABLE_INTERRUPTS() ((void)0)
BaseType_t xTaskCreatePinnedToCore(void (*f)(void *), const char *name, uint32_t stack, void *arg, UBaseType_t priority, void *handle, BaseType_t core);
void vTaskDelay(TickType_t t);
void vTaskDelayUntil(TickType_t *last, TickType_t t);
TickType_t xTaskGetTickCount(void);
BaseType_t xPortGetCoreID(void);

typedef pthread_mutex_t *SemaphoreHandle_t;
SemaphoreHandle_t xSemaphoreCreateMutex(void);
BaseType_t xSemaphoreTake(SemaphoreHandle_t m, TickType_t t);
BaseType_t xSemaphoreGive(SemaphoreHandle_t m);

typedef struct test_queue *QueueHandle_t;
QueueHandle_t xQueueCreate(UBaseType_t length, UBaseType_t size);
BaseType_t xQueueSend(QueueHandle_t q, const void *item, TickType_t t);
BaseType_t xQueueReceive(QueueHandle_t q, void *item, TickType_t t);
BaseType_t xQueueReset(QueueHandle_t q);
UBaseType_t uxQueueMessagesWaiting(QueueHandle_t q);
UBaseType_t uxQueueSpacesAvailable(QueueHandle_t q);

typedef struct test_group *EventGroupHandle_t;
EventGroupHandle_t xEventGroupCreate(void);
UBaseType_t xEventGroupWaitBits(EventGroupHandle_t g, UBaseType_t bits, BaseType_t clear, BaseType_t all, TickType_t t);
UBaseType_t xEventGroupSetBits(EventGroupHandle_t g, UBaseType_t bits);
UBaseType_t xEventGroupClearBits(EventGroupHandle_t g, UBaseType_t bits);

// The network is the computer's own, and always there.
typedef const char *esp_event_base_t;
extern const esp_event_base_t IP_EVENT, ETH_EVENT;
enum { IP_EVENT_ETH_GOT_IP, ETHERNET_EVENT_DISCONNECTED, ESP_EVENT_ANY_ID };
typedef struct { struct { int ip; } ip_info; } ip_event_got_ip_t;
#define IPSTR "%d"
#define IP2STR(x) (*(x))
typedef void (*esp_event_handler_t)(void *arg, esp_event_base_t base, int32_t id, void *data);
esp_err_t esp_event_handler_register(esp_event_base_t base, int32_t id, esp_event_handler_t f, void *arg);
typedef void *esp_eth_handle_t;
esp_err_t esp_eth_start(esp_eth_handle_t h);
typedef int esp_eth_mac_t, esp_eth_phy_t, esp_eth_config_t, esp_netif_config_t, esp_netif_t;
typedef struct { int unused; } eth_mac_config_t;
typedef struct { int autonego_timeout_ms, reset_gpio_num; } eth_phy_config_t;
#define ETH_MAC_DEFAULT_CONFIG() {0}
#define ETH_PHY_DEFAULT_CONFIG() {0}
#define ETH_DEFAULT_CONFIG(mac, phy) ((void)(mac), (void)(phy), 0)
#define ESP_NETIF_DEFAULT_ETH() 0
#define esp_eth_mac_new_openeth(c) ((void)(c), (esp_eth_mac_t *)NULL)
#define esp_eth_phy_new_generic(c) ((void)(c), (esp_eth_phy_t *)NULL)
#define esp_eth_driver_install(c, h) ((void)(c), (void)(h), ESP_OK)
#define esp_netif_init() ESP_OK
#define esp_event_loop_create_default() ESP_OK
#define esp_netif_new(c) ((void)(c), (esp_netif_t *)NULL)
#define esp_eth_new_netif_glue(h) (h)
#define esp_netif_attach(n, g) ((void)(n), (void)(g), ESP_OK)
