// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The bench board: an ESP32-S3 with a WM8960 audio codec, a PTT guard and a
// squelch line. The README has the wiring.
#include <string.h>

#include "driver/gpio.h"
#include "driver/gptimer.h"
#include "driver/i2c_master.h"
#include "driver/i2s_std.h"
#include "esp_attr.h"
#include "esp_check.h"
#include "freertos/FreeRTOS.h"
#include "freertos/semphr.h"
#include "freertos/task.h"
#include "hal/gpio_ll.h"
#include "node.h"

static const char TAG[] = "board";
const char port_name[] = "ESP32-S3 bench interface (WM8960)";

// ---- PTT
//
// The transmitter is keyed only while the PTT pin sends pulses, because the
// guard circuit lets nothing but changes through. The pulses come from a timer
// interrupt, and only until keyed_until. A program that hangs or stops therefore
// releases PTT, whatever level it leaves on the pin.

#define PULSE_US 250
#define KEY_US 60000

static int64_t keyed_until;
static portMUX_TYPE key_lock = portMUX_INITIALIZER_UNLOCKED;

static bool IRAM_ATTR on_pulse(gptimer_handle_t t, const gptimer_alarm_event_data_t *e, void *arg) {
    static bool high;
    portENTER_CRITICAL_ISR(&key_lock);
    high = !high && esp_timer_get_time() < keyed_until;
    portEXIT_CRITICAL_ISR(&key_lock);
    gpio_ll_set_level(&GPIO, CONFIG_LFM_PTT, high);
    return false;
}

void port_init(void) {
    ESP_ERROR_CHECK(gpio_set_level(CONFIG_LFM_PTT, 0));
    gpio_config_t out = {.pin_bit_mask = 1ULL << CONFIG_LFM_PTT, .mode = GPIO_MODE_OUTPUT};
    ESP_ERROR_CHECK(gpio_config(&out));
    gpio_config_t in = {.pin_bit_mask = 1ULL << CONFIG_LFM_SQUELCH, .mode = GPIO_MODE_INPUT, .pull_up_en = GPIO_PULLUP_ENABLE};
    ESP_ERROR_CHECK(gpio_config(&in));
}

static void key_until(int64_t t) {
    portENTER_CRITICAL(&key_lock);
    keyed_until = t;
    portEXIT_CRITICAL(&key_lock);
}
void port_key(void) { key_until(esp_timer_get_time() + KEY_US); }
void port_release(void) { key_until(0); }
bool port_ptt(void) {
    portENTER_CRITICAL(&key_lock);
    bool on = esp_timer_get_time() < keyed_until;
    portEXIT_CRITICAL(&key_lock);
    return on;
}

static void start_pulses(void) {
    gptimer_handle_t t;
    gptimer_config_t c = {.clk_src = GPTIMER_CLK_SRC_DEFAULT, .direction = GPTIMER_COUNT_UP, .resolution_hz = 1000000};
    gptimer_event_callbacks_t cb = {.on_alarm = on_pulse};
    gptimer_alarm_config_t alarm = {.alarm_count = PULSE_US, .flags.auto_reload_on_alarm = true};
    ESP_ERROR_CHECK(gptimer_new_timer(&c, &t));
    ESP_ERROR_CHECK(gptimer_register_event_callbacks(t, &cb, NULL));
    ESP_ERROR_CHECK(gptimer_enable(t));
    ESP_ERROR_CHECK(gptimer_set_alarm_action(t, &alarm));
    ESP_ERROR_CHECK(gptimer_start(t));
}

// ---- Codec

#define WM8960_ADDRESS 0x1a
#define I2C_MS 50

static i2c_master_dev_handle_t codec;
static SemaphoreHandle_t set_lock;
static radio_setup set = {.rx_level = 50, .tx_level = 10};
static bool set_changed;
static volatile bool codec_ok, squelch_open;
static volatile unsigned starts, faults;

// put writes a register: 7 bits of number and 9 bits of value.
static esp_err_t put(uint8_t reg, uint16_t value) {
    uint8_t b[2] = {(uint8_t)(reg << 1 | value >> 8), (uint8_t)value};
    return i2c_master_transmit(codec, b, 2, I2C_MS);
}

typedef struct { uint8_t reg; uint16_t value; } setting;

static esp_err_t put_all(const setting *s, size_t n) {
    for (; n--; s++) ESP_RETURN_ON_ERROR(put(s->reg, s->value), TAG, "register %d", s->reg);
    return ESP_OK;
}
#define PUT(...) ESP_RETURN_ON_ERROR(put_all((const setting[]){__VA_ARGS__}, sizeof((const setting[]){__VA_ARGS__}) / sizeof(setting)), TAG, "the codec does not answer")

static esp_err_t put_levels(const radio_setup *s) {
    // Receiving: -17.25 to +12.75 dB in steps of 0.75, and 20 dB more with boost.
    uint16_t rx = (uint16_t)(s->rx_level * 40 / 100);
    // Transmitting: -40 to 0 dB, and nothing at all at 0.
    uint16_t tx = s->tx_level ? (uint16_t)(0x79 - 40 + s->tx_level * 40 / 100) : 0;
    PUT({0, 0x100 | rx},                          // left input, sent to the chip at once
        {32, s->rx_boost ? 0x128 : 0x108},        // LINPUT1 through both amplifiers
        {2, 0x100 | tx});                         // headphone left
    return ESP_OK;
}

static esp_err_t start_codec(const radio_setup *s) {
    PUT({15, 0},                                  // reset
        {28, 0x9c},                               // against a pop: charge slowly
        {26, 0x040},                              // headphone left on
        {25, 0x080});                             // reference voltage, 50 kohm
    vTaskDelay(pdMS_TO_TICKS(150));
    PUT({25, 0x0c0}, {28, 0x08},
        // The board has a crystal of 24 MHz: 24 / 2 * 8.192 / 4 / 2 = 12.288 MHz
        {52, 0x38}, {53, 0x31}, {54, 0x26}, {55, 0xe8},
        {26, 0x141},                              // DAC left, headphone left, PLL
        {4, 0x0dd},                               // both ways 12.288 MHz / 3 / 256 = 16 kHz, from the PLL
        {8, 0x1c9},                               // bit clock 12.288 MHz / 12 = 1.024 MHz
        {9, 0x040},                               // one frame clock for both ways
        {7, 0x042},                               // the codec gives the clocks; I2S, 16 bits
        {25, 0x0e8},                              // input amplifier and ADC left
        {47, 0x028},                              // input amplifier and output mixer left
        {34, 0x150},                              // DAC to the output mixer
        {21, 0x1c3}, {10, 0x1ff},                 // digital levels 0 dB
        {5, 0x000});                              // sound on; the filter against direct current stays on
    return put_levels(s);
}

void port_configure(const radio_setup *s) {
    xSemaphoreTake(set_lock, portMAX_DELAY);
    set = *s;
    set_changed = true;
    xSemaphoreGive(set_lock);
}

static radio_setup current(void) {
    xSemaphoreTake(set_lock, portMAX_DELAY);
    radio_setup s = set;
    set_changed = false;
    xSemaphoreGive(set_lock);
    return s;
}

// poll_squelch needs the same level three times in a row, 60 ms.
static void poll_squelch(bool high_is_open) {
    static int same;
    bool open = gpio_get_level(CONFIG_LFM_SQUELCH) == (high_is_open ? 1 : 0);
    if (open == squelch_open) same = 0;
    else if (++same >= 3) squelch_open = open, same = 0;
}

static i2s_chan_handle_t to_codec, from_codec;

// serve runs the codec until it fails. Its clock sets the pace.
static esp_err_t serve(void) {
    static int16_t stereo[FRAME_SAMPLES * 2], mono[FRAME_SAMPLES];
    radio_setup s = current();
    ESP_RETURN_ON_ERROR(start_codec(&s), TAG, "start");
    ESP_RETURN_ON_ERROR(i2s_channel_enable(to_codec), TAG, "start");
    ESP_RETURN_ON_ERROR(i2s_channel_enable(from_codec), TAG, "start");
    esp_err_t e = ESP_OK;
    for (int i = 0; e == ESP_OK; i++) {
        size_t n;
        e = i2s_channel_read(from_codec, stereo, sizeof stereo, &n, 100);
        if (e != ESP_OK) break;
        if (i == 25) { // the first half second is the codec settling
            codec_ok = true;
            starts++;
            ESP_LOGI(TAG, "the audio codec works");
        }
        for (int k = 0; k < FRAME_SAMPLES; k++) mono[k] = stereo[2 * k];
        poll_squelch(s.squelch_high);
        if (codec_ok) radio_heard(mono);
        radio_to_play(mono);
        for (int k = 0; k < FRAME_SAMPLES; k++) stereo[2 * k] = stereo[2 * k + 1] = mono[k];
        e = i2s_channel_write(to_codec, stereo, sizeof stereo, &n, 100);
        if (e != ESP_OK) break;
        // Once a second, a codec that has lost its settings or its power shows
        // by not answering.
        if (set_changed || i % 50 == 0) {
            s = current();
            e = put_levels(&s);
        }
    }
    codec_ok = squelch_open = false;
    faults++;
    i2s_channel_disable(from_codec);
    i2s_channel_disable(to_codec);
    return e;
}

static void audio_task(void *arg) {
    for (;;) {
        ESP_LOGE(TAG, "the audio codec cannot be used: %s", esp_err_to_name(serve()));
        vTaskDelay(pdMS_TO_TICKS(1000));
    }
}

void port_start(void) {
    set_lock = xSemaphoreCreateMutex();
    i2c_master_bus_config_t bus = {
        .i2c_port = -1, .sda_io_num = CONFIG_LFM_I2C_SDA, .scl_io_num = CONFIG_LFM_I2C_SCL,
        .clk_source = I2C_CLK_SRC_DEFAULT, .glitch_ignore_cnt = 7, .flags.enable_internal_pullup = true,
    };
    i2c_master_bus_handle_t h;
    ESP_ERROR_CHECK(i2c_new_master_bus(&bus, &h));
    i2c_device_config_t dev = {.dev_addr_length = I2C_ADDR_BIT_LEN_7, .device_address = WM8960_ADDRESS, .scl_speed_hz = 100000};
    ESP_ERROR_CHECK(i2c_master_bus_add_device(h, &dev, &codec));

    i2s_chan_config_t chan = I2S_CHANNEL_DEFAULT_CONFIG(I2S_NUM_0, I2S_ROLE_SLAVE);
    chan.dma_desc_num = 4;
    chan.dma_frame_num = FRAME_SAMPLES / 2;
    chan.auto_clear = true; // silence, not the last sound again and again
    ESP_ERROR_CHECK(i2s_new_channel(&chan, &to_codec, &from_codec));
    i2s_std_config_t std = {
        .clk_cfg = I2S_STD_CLK_DEFAULT_CONFIG(SAMPLE_RATE),
        .slot_cfg = I2S_STD_PHILIPS_SLOT_DEFAULT_CONFIG(I2S_DATA_BIT_WIDTH_16BIT, I2S_SLOT_MODE_STEREO),
        .gpio_cfg = {.mclk = I2S_GPIO_UNUSED, .bclk = CONFIG_LFM_I2S_BCLK, .ws = CONFIG_LFM_I2S_LRCLK, .dout = CONFIG_LFM_I2S_DOUT, .din = CONFIG_LFM_I2S_DIN},
    };
    std.clk_cfg.bclk_div = 8;
    std.slot_cfg.slot_bit_width = I2S_SLOT_BIT_WIDTH_32BIT;
    std.slot_cfg.ws_width = 32;
    ESP_ERROR_CHECK(i2s_channel_init_std_mode(to_codec, &std));
    ESP_ERROR_CHECK(i2s_channel_init_std_mode(from_codec, &std));
    start_pulses();
    BaseType_t ok = xTaskCreatePinnedToCore(audio_task, "audio", 5000, NULL, 20, NULL, 1);
    assert(ok == pdPASS);
}

bool port_ok(void) { return codec_ok; }
bool port_squelch(void) { return squelch_open; }
void port_describe(char *out, size_t size) {
    snprintf(out, size, "codec started %u times, stopped %u times, squelch line now %s", starts, faults, gpio_get_level(CONFIG_LFM_SQUELCH) ? "high" : "low");
}
