// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The stand-in for ESP-IDF. See esp_idf.h.
#include "esp_idf.h"

#include <string.h>
#include <sys/prctl.h>
#include <sys/random.h>
#include <sys/time.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

// ---- System

static struct timespec started;
static char **args;

__attribute__((weak)) int64_t esp_timer_get_time(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return (t.tv_sec - started.tv_sec) * 1000000LL + (t.tv_nsec - started.tv_nsec) / 1000;
}

void esp_fill_random(void *b, size_t n) {
    if (getentropy(b, n)) abort();
}

uint32_t esp_random(void) {
    uint32_t x;
    esp_fill_random(&x, sizeof x);
    return x;
}

void bootloader_random_enable(void) {}

void esp_restart(void) {
    fflush(NULL);
    closefrom(3);
    prctl(PR_SET_PDEATHSIG, SIGKILL); // each thread has its own
    execv("/proc/self/exe", args);
    abort();
}

uint32_t esp_get_free_heap_size(void) { return 1; }
uint32_t esp_get_minimum_free_heap_size(void) { return 1; }

void test_log(char level, const char *tag, const char *format, ...) {
    char b[2000];
    va_list a;
    va_start(a, format);
    vsnprintf(b, sizeof b, format, a);
    va_end(a);
    printf("%c (%lld) %s: %s\n", level, (long long)esp_timer_get_time() / 1000, tag, b);
}

// The board's clock starts in 1970. The linker puts these in place of the
// computer's own.
static _Atomic int64_t clock_offset;

int __wrap_settimeofday(const struct timeval *tv, const void *zone) {
    clock_offset = tv->tv_sec - esp_timer_get_time() / 1000000;
    return 0;
}

time_t __wrap_time(time_t *out) {
    time_t t = (time_t)(clock_offset + esp_timer_get_time() / 1000000);
    if (out) *out = t;
    return t;
}

// ---- Stored values

static FILE *value(const char *key, const char *mode) {
    char path[300];
    snprintf(path, sizeof path, "%s/%s", getenv("LFM_NVS"), key);
    return fopen(path, mode);
}

esp_err_t nvs_flash_init(void) { return ESP_OK; }
esp_err_t nvs_flash_erase(void) {
    static const char *const keys[] = {"identity", "clock"};
    for (int i = 0; i < 2; i++) {
        char path[300];
        snprintf(path, sizeof path, "%s/%s", getenv("LFM_NVS"), keys[i]);
        unlink(path);
    }
    return ESP_OK;
}
esp_err_t nvs_open(const char *space, int mode, nvs_handle_t *h) {
    *h = 1;
    return ESP_OK;
}
void nvs_close(nvs_handle_t h) {}
esp_err_t nvs_commit(nvs_handle_t h) { return ESP_OK; }

esp_err_t nvs_get_blob(nvs_handle_t h, const char *key, void *out, size_t *size) {
    FILE *f = value(key, "rb");
    if (!f) return 1;
    *size = fread(out, 1, *size, f);
    fclose(f);
    return ESP_OK;
}

esp_err_t nvs_set_blob(nvs_handle_t h, const char *key, const void *in, size_t size) {
    FILE *f = value(key, "wb");
    if (!f) return 1;
    bool ok = fwrite(in, 1, size, f) == size;
    return fclose(f) || !ok;
}

esp_err_t nvs_get_i64(nvs_handle_t h, const char *key, int64_t *out) {
    size_t size = sizeof *out;
    return nvs_get_blob(h, key, out, &size);
}

esp_err_t nvs_set_i64(nvs_handle_t h, const char *key, int64_t v) { return nvs_set_blob(h, key, &v, sizeof v); }

// ---- Console

int uart_driver_install(int port, int rx, int tx, int queue_size, void *queue, int flags) { return ESP_OK; }

int uart_read_bytes(int port, void *b, uint32_t n, uint32_t ticks) {
    ssize_t got = read(STDIN_FILENO, b, 1);
    if (got <= 0) pause(); // nobody will type any more
    return (int)got;
}

// ---- FreeRTOS

BaseType_t xTaskCreatePinnedToCore(void (*f)(void *), const char *name, uint32_t stack, void *arg, UBaseType_t priority, void *handle, BaseType_t core) {
    pthread_t t;
    pthread_attr_t a;
    pthread_attr_init(&a);
    pthread_attr_setstacksize(&a, 8 << 20); // the checkers need more than the board
    pthread_attr_setdetachstate(&a, PTHREAD_CREATE_DETACHED);
    int problem = pthread_create(&t, &a, (void *(*)(void *))(void *)f, arg);
    pthread_attr_destroy(&a);
    return !problem;
}

TickType_t xTaskGetTickCount(void) { return (TickType_t)(esp_timer_get_time() / 1000); }
void vTaskDelay(TickType_t t) { usleep(t * 1000); }
void vTaskDelayUntil(TickType_t *last, TickType_t t) {
    *last += t;
    int32_t left = (int32_t)(*last - xTaskGetTickCount());
    if (left > 0) usleep((useconds_t)left * 1000);
}
BaseType_t xPortGetCoreID(void) { return 0; }

SemaphoreHandle_t xSemaphoreCreateMutex(void) {
    pthread_mutex_t *m = malloc(sizeof *m);
    if (m) pthread_mutex_init(m, NULL);
    return m;
}
BaseType_t xSemaphoreTake(SemaphoreHandle_t m, TickType_t t) { return !pthread_mutex_lock(m); }
BaseType_t xSemaphoreGive(SemaphoreHandle_t m) { return !pthread_mutex_unlock(m); }

// Nothing in main/ waits for a queue, so neither does this.
struct test_queue {
    pthread_mutex_t lock;
    UBaseType_t length, size, first, used;
    uint8_t items[];
};

QueueHandle_t xQueueCreate(UBaseType_t length, UBaseType_t size) {
    QueueHandle_t q = calloc(1, sizeof *q + (size_t)length * size);
    if (!q) return NULL;
    pthread_mutex_init(&q->lock, NULL);
    q->length = length, q->size = size;
    return q;
}

BaseType_t xQueueSend(QueueHandle_t q, const void *item, TickType_t t) {
    pthread_mutex_lock(&q->lock);
    bool ok = q->used < q->length;
    if (ok) memcpy(q->items + (size_t)((q->first + q->used++) % q->length) * q->size, item, q->size);
    pthread_mutex_unlock(&q->lock);
    return ok;
}

BaseType_t xQueueReceive(QueueHandle_t q, void *item, TickType_t t) {
    pthread_mutex_lock(&q->lock);
    bool ok = q->used > 0;
    if (ok) {
        memcpy(item, q->items + (size_t)q->first * q->size, q->size);
        q->first = (q->first + 1) % q->length;
        q->used--;
    }
    pthread_mutex_unlock(&q->lock);
    return ok;
}

BaseType_t xQueueReset(QueueHandle_t q) {
    pthread_mutex_lock(&q->lock);
    q->used = 0;
    pthread_mutex_unlock(&q->lock);
    return pdPASS;
}

UBaseType_t uxQueueMessagesWaiting(QueueHandle_t q) {
    pthread_mutex_lock(&q->lock);
    UBaseType_t n = q->used;
    pthread_mutex_unlock(&q->lock);
    return n;
}

UBaseType_t uxQueueSpacesAvailable(QueueHandle_t q) { return q->length - uxQueueMessagesWaiting(q); }

// ---- Network

const esp_event_base_t IP_EVENT = "ip", ETH_EVENT = "eth";
static esp_event_handler_t handler;

esp_err_t esp_event_handler_register(esp_event_base_t base, int32_t id, esp_event_handler_t f, void *arg) {
    handler = f;
    return ESP_OK;
}

esp_err_t esp_eth_start(esp_eth_handle_t h) {
    ip_event_got_ip_t e = {0};
    handler(NULL, IP_EVENT, IP_EVENT_ETH_GOT_IP, &e);
    return ESP_OK;
}

EventGroupHandle_t xEventGroupCreate(void) {
    static char group;
    return (EventGroupHandle_t)(void *)&group;
}
UBaseType_t xEventGroupWaitBits(EventGroupHandle_t g, UBaseType_t bits, BaseType_t clear, BaseType_t all, TickType_t t) { return bits; }
UBaseType_t xEventGroupSetBits(EventGroupHandle_t g, UBaseType_t bits) { return bits; }
UBaseType_t xEventGroupClearBits(EventGroupHandle_t g, UBaseType_t bits) { return 0; }

// ---- Program

#ifdef LFM_FUZZ
// wolfSSL needs it, and not every target contains net.c.
__attribute__((weak)) int lfm_random_seed(unsigned char *out, unsigned size) {
    esp_fill_random(out, size);
    return 0;
}
#else
void app_main(void);

// A crash must look like one, not like a finding of the checkers.
const char *__asan_default_options(void) { return "handle_segv=0:handle_abort=0:detect_leaks=0"; }

int main(int argc, char **argv) {
    setvbuf(stdout, NULL, _IOLBF, 0);
    // Like the board, the program starts again after a crash.
    for (;;) {
        pid_t child = fork();
        if (!child) break;
        int status;
        if (child < 0 || waitpid(child, &status, 0) < 0) return 1;
        if (!WIFSIGNALED(status)) return WEXITSTATUS(status); // a memory error
        printf("crashed with signal %d\n", WTERMSIG(status));
    }
    prctl(PR_SET_PDEATHSIG, SIGKILL);
    args = argv;
    clock_gettime(CLOCK_MONOTONIC, &started);
    app_main();
    for (;;) pause();
}
#endif
