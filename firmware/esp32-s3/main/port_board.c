// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// The bench board: an ESP32-S3 with an SGTL5000 audio codec, a PTT guard and a
// squelch line. The README has the wiring.
#include <math.h>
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
const char port_name[] = "ESP32-S3 bench interface (SGTL5000)";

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

#define SGTL5000_ADDRESS 0x0a
#define I2C_MS 50

// Registers of the codec.
enum {
    CHIP_ID = 0x00, DIG_POWER = 0x02, CLK_CTRL = 0x04, I2S_CTRL = 0x06, SSS_CTRL = 0x0a, ADCDAC_CTRL = 0x0e, DAC_VOL = 0x10,
    ANA_ADC_CTRL = 0x20, ANA_CTRL = 0x24, LINREG_CTRL = 0x26, REF_CTRL = 0x28, LINE_OUT_CTRL = 0x2c, LINE_OUT_VOL = 0x2e,
    ANA_POWER = 0x30,
};
#define DIG_POWER_ON 0x0063 // ADC, DAC, and I2S both ways

static i2c_master_dev_handle_t codec;
static SemaphoreHandle_t set_lock;
static radio_setup set = {.rx_level = 50, .tx_level = 10};
static bool set_changed;
static volatile bool codec_ok, squelch_open;
static volatile unsigned starts, faults;
static int32_t rx_gain; // 4096 is 0 dB

static esp_err_t put(uint8_t reg, uint16_t value) {
    uint8_t b[4] = {0, reg, (uint8_t)(value >> 8), (uint8_t)value};
    return i2c_master_transmit(codec, b, sizeof b, I2C_MS);
}

static esp_err_t get(uint8_t reg, uint16_t *value) {
    uint8_t a[2] = {0, reg}, b[2];
    esp_err_t e = i2c_master_transmit_receive(codec, a, sizeof a, b, sizeof b, I2C_MS);
    *value = e == ESP_OK ? (uint16_t)(b[0] << 8 | b[1]) : 0;
    return e;
}

typedef struct { uint8_t reg; uint16_t value; } setting;

static esp_err_t put_all(const setting *s, size_t n) {
    for (; n--; s++) ESP_RETURN_ON_ERROR(put(s->reg, s->value), TAG, "register %d", s->reg);
    return ESP_OK;
}
#define PUT(...) ESP_RETURN_ON_ERROR(put_all((const setting[]){__VA_ARGS__}, sizeof((const setting[]){__VA_ARGS__}) / sizeof(setting)), TAG, "the codec does not answer")

static esp_err_t put_levels(const radio_setup *s) {
    // Receiving: -18 to +12 dB, and 20 dB more with boost. The input amplifier
    // does -6 to +16.5 dB of it, in steps of 1.5, and the program the rest.
    int rx = -180 + 3 * s->rx_level + (s->rx_boost ? 200 : 0); // tenths of a dB
    int step = rx < -60 ? 0 : (rx + 60) / 15;
    if (step > 15) step = 15;
    rx_gain = (int32_t)(4096 * powf(10, (float)(rx + 60 - 15 * step) / 200));
    // Transmitting: -40 to 0 dB in steps of 0.5, and nothing at all at 0.
    int tx = s->tx_level ? 0x3c + (100 - s->tx_level) * 80 / 100 : 0xfc;
    PUT({ANA_ADC_CTRL, (uint16_t)(0x100 | step << 4 | step)}, {DAC_VOL, (uint16_t)(tx << 8 | tx)});
    return ESP_OK;
}

// check finds a codec that does not answer, or that has lost its power and with
// it the settings.
static esp_err_t check(void) {
    uint16_t v;
    ESP_RETURN_ON_ERROR(get(DIG_POWER, &v), TAG, "the codec does not answer");
    return v == DIG_POWER_ON ? ESP_OK : ESP_ERR_INVALID_STATE;
}

// start_codec needs the master clock running: without it the chip does not
// answer. The values are for the audio shield, which gives the chip 3.3 V and
// makes the 1.8 V for its digital part.
static esp_err_t start_codec(const radio_setup *s) {
    uint16_t id;
    vTaskDelay(pdMS_TO_TICKS(10));
    ESP_RETURN_ON_ERROR(get(CHIP_ID, &id), TAG, "the codec does not answer");
    ESP_RETURN_ON_FALSE(id >> 8 == 0xa0, ESP_ERR_NOT_FOUND, TAG, "this is not an SGTL5000: %04x", id);
    PUT({ANA_CTRL, 0x0115},                       // everything silent; the ADC listens to the line input
        {ANA_POWER, 0x4060},                      // the digital supply comes from outside
        {LINREG_CTRL, 0x006c},                    // charge pump from the 3.3 V
        {REF_CTRL, 0x01ed},                       // analog ground 1.55 V, less current, slow start against a pop
        {LINE_OUT_CTRL, 0x031e},                  // the same for the line output, 0.36 mA
        {LINE_OUT_VOL, 0x0f0f},                   // full scale is 1 V
        {ANA_POWER, 0x40eb},                      // line output, ADC and DAC on; no headphones
        {CLK_CTRL, 0x0010},                       // 32 kHz / 2, and the master clock is 256 * 32 kHz
        {I2S_CTRL, 0x0030},                       // the ESP32 gives the clocks; I2S, 16 of 32 bits
        {SSS_CTRL, 0x0010},                       // ADC to I2S, I2S to DAC
        {DIG_POWER, DIG_POWER_ON},
        {ADCDAC_CTRL, 0x0200});                   // DAC on; the filter against direct current stays on
    ESP_RETURN_ON_ERROR(put_levels(s), TAG, "levels");
    vTaskDelay(pdMS_TO_TICKS(450));               // the slow start
    PUT({ANA_CTRL, 0x0014});                      // line input and line output on
    return check();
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

static int16_t louder(int16_t v) {
    int32_t x = v * rx_gain / 4096;
    return (int16_t)(x > INT16_MAX ? INT16_MAX : x < INT16_MIN ? INT16_MIN : x);
}

// serve runs the codec until it fails. The sound clock sets the pace.
static esp_err_t serve(void) {
    static int16_t stereo[FRAME_SAMPLES * 2], mono[FRAME_SAMPLES];
    radio_setup s = current();
    ESP_RETURN_ON_ERROR(i2s_channel_enable(to_codec), TAG, "start");
    ESP_RETURN_ON_ERROR(i2s_channel_enable(from_codec), TAG, "start");
    esp_err_t e = start_codec(&s);
    for (int i = 0; e == ESP_OK; i++) {
        size_t n;
        e = i2s_channel_read(from_codec, stereo, sizeof stereo, &n, 100);
        if (e != ESP_OK) break;
        if (i == 25) { // the first half second is the codec settling
            codec_ok = true;
            starts++;
            ESP_LOGI(TAG, "the audio codec works");
        }
        for (int k = 0; k < FRAME_SAMPLES; k++) mono[k] = louder(stereo[2 * k]);
        poll_squelch(s.squelch_high);
        if (codec_ok) radio_heard(mono);
        radio_to_play(mono);
        for (int k = 0; k < FRAME_SAMPLES; k++) stereo[2 * k] = stereo[2 * k + 1] = mono[k];
        e = i2s_channel_write(to_codec, stereo, sizeof stereo, &n, 100);
        if (e != ESP_OK) break;
        if (set_changed) {
            s = current();
            e = put_levels(&s);
        } else if (i % 50 == 0) { // once a second
            e = check();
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
    i2c_device_config_t dev = {.dev_addr_length = I2C_ADDR_BIT_LEN_7, .device_address = SGTL5000_ADDRESS, .scl_speed_hz = 100000};
    ESP_ERROR_CHECK(i2c_master_bus_add_device(h, &dev, &codec));

    i2s_chan_config_t chan = I2S_CHANNEL_DEFAULT_CONFIG(I2S_NUM_0, I2S_ROLE_MASTER);
    chan.dma_desc_num = 4;
    chan.dma_frame_num = FRAME_SAMPLES / 2;
    chan.auto_clear = true; // silence, not the last sound again and again
    ESP_ERROR_CHECK(i2s_new_channel(&chan, &to_codec, &from_codec));
    i2s_std_config_t std = {
        .clk_cfg = I2S_STD_CLK_DEFAULT_CONFIG(SAMPLE_RATE),
        .slot_cfg = I2S_STD_PHILIPS_SLOT_DEFAULT_CONFIG(I2S_DATA_BIT_WIDTH_16BIT, I2S_SLOT_MODE_STEREO),
        .gpio_cfg = {.mclk = CONFIG_LFM_I2S_MCLK, .bclk = CONFIG_LFM_I2S_BCLK, .ws = CONFIG_LFM_I2S_LRCLK, .dout = CONFIG_LFM_I2S_DOUT, .din = CONFIG_LFM_I2S_DIN},
    };
    std.clk_cfg.mclk_multiple = I2S_MCLK_MULTIPLE_512; // 8.192 MHz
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
