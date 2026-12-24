// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <errno.h>
#include <fcntl.h>
#include <netdb.h>
#include <string.h>
#include <strings.h>
#include <sys/socket.h>
#include <unistd.h>

#include "esp_eth.h"
#include "esp_event.h"
#include "esp_mac.h"
#include "esp_netif.h"
#include "esp_random.h"
#include "freertos/FreeRTOS.h"
#include "freertos/event_groups.h"
#include "freertos/semphr.h"
#include "netinet/tcp.h"
#include "node.h"
#include "wolfssl/wolfcrypt/settings.h"
#include "wolfssl/ssl.h"
#if CONFIG_LFM_SIMULATED
#include "esp_eth_mac_openeth.h"
#else
#include "driver/gpio.h"
#include "driver/spi_master.h"
#include "esp_eth_mac_w5500.h"
#include "esp_eth_phy_w5500.h"
#endif

static const char TAG[] = "net";

// The name in every control node's certificate, link.ServerName.
#define SERVER_NAME "control.lfmconnect.internal"
#define CONNECT_MS 10000

// One handshake at a time: it needs the most memory, and wolfSSL is built for a
// single thread at that point.
static SemaphoreHandle_t handshake;
static EventGroupHandle_t have_address;

// ---- Ethernet

static void on_event(void *arg, esp_event_base_t base, int32_t id, void *data) {
    if (base == IP_EVENT && id == IP_EVENT_ETH_GOT_IP) {
        ESP_LOGI(TAG, "address " IPSTR, IP2STR(&((ip_event_got_ip_t *)data)->ip_info.ip));
        xEventGroupSetBits(have_address, 1);
    } else if (base == ETH_EVENT && id == ETHERNET_EVENT_DISCONNECTED) {
        ESP_LOGW(TAG, "the network cable is out");
        xEventGroupClearBits(have_address, 1);
    }
}

static esp_eth_handle_t open_ethernet(void) {
    eth_mac_config_t mc = ETH_MAC_DEFAULT_CONFIG();
    eth_phy_config_t pc = ETH_PHY_DEFAULT_CONFIG();
#if CONFIG_LFM_SIMULATED
    pc.autonego_timeout_ms = 100;
    pc.reset_gpio_num = -1;
    esp_eth_mac_t *mac = esp_eth_mac_new_openeth(&mc);
    esp_eth_phy_t *phy = esp_eth_phy_new_generic(&pc);
#else
    spi_bus_config_t bus = {
        .miso_io_num = CONFIG_LFM_ETH_MISO, .mosi_io_num = CONFIG_LFM_ETH_MOSI, .sclk_io_num = CONFIG_LFM_ETH_SCLK,
        .quadwp_io_num = -1, .quadhd_io_num = -1,
    };
    ESP_ERROR_CHECK(gpio_install_isr_service(0));
    ESP_ERROR_CHECK(spi_bus_initialize(SPI2_HOST, &bus, SPI_DMA_CH_AUTO));
    spi_device_interface_config_t dev = {
        .mode = 0, .clock_speed_hz = 20 * 1000 * 1000, .queue_size = 16, .spics_io_num = CONFIG_LFM_ETH_CS,
    };
    eth_w5500_config_t wc = ETH_W5500_DEFAULT_CONFIG(SPI2_HOST, &dev);
    wc.base.int_gpio_num = CONFIG_LFM_ETH_INT;
    pc.reset_gpio_num = CONFIG_LFM_ETH_RST;
    mc.rx_task_stack_size = 4096;
    esp_eth_mac_t *mac = esp_eth_mac_new_w5500(&wc, &mc);
    esp_eth_phy_t *phy = esp_eth_phy_new_w5500(&pc);
#endif
    esp_eth_config_t ec = ETH_DEFAULT_CONFIG(mac, phy);
    esp_eth_handle_t eth = NULL;
    ESP_ERROR_CHECK(esp_eth_driver_install(&ec, &eth));
#if !CONFIG_LFM_SIMULATED
    uint8_t address[6]; // the network chip has none of its own
    ESP_ERROR_CHECK(esp_read_mac(address, ESP_MAC_ETH));
    ESP_ERROR_CHECK(esp_eth_ioctl(eth, ETH_CMD_S_MAC_ADDR, address));
#endif
    return eth;
}

void net_start(void) {
    handshake = xSemaphoreCreateMutex();
    have_address = xEventGroupCreate();
    wolfSSL_Init();
    ESP_ERROR_CHECK(esp_netif_init());
    ESP_ERROR_CHECK(esp_event_loop_create_default());
    esp_netif_config_t nc = ESP_NETIF_DEFAULT_ETH();
    esp_netif_t *nif = esp_netif_new(&nc);
    esp_eth_handle_t eth = open_ethernet();
    ESP_ERROR_CHECK(esp_netif_attach(nif, esp_eth_new_netif_glue(eth)));
    ESP_ERROR_CHECK(esp_event_handler_register(IP_EVENT, IP_EVENT_ETH_GOT_IP, on_event, NULL));
    ESP_ERROR_CHECK(esp_event_handler_register(ETH_EVENT, ESP_EVENT_ANY_ID, on_event, NULL));
    ESP_ERROR_CHECK(esp_eth_start(eth));
}

bool net_wait(int ms) {
    return xEventGroupWaitBits(have_address, 1, pdFALSE, pdTRUE, ms < 0 ? portMAX_DELAY : pdMS_TO_TICKS(ms)) & 1;
}

// ---- TLS

int lfm_random_seed(unsigned char *out, unsigned int n) {
    esp_fill_random(out, n);
    return 0;
}

static int io_recv(WOLFSSL *ssl, char *b, int n, void *ctx) {
    ssize_t r = recv(*(int *)ctx, b, (size_t)n, 0);
    if (r > 0) return (int)r;
    if (r == 0) return WOLFSSL_CBIO_ERR_CONN_CLOSE;
    return errno == EAGAIN || errno == EWOULDBLOCK ? WOLFSSL_CBIO_ERR_WANT_READ : WOLFSSL_CBIO_ERR_GENERAL;
}

static int io_send(WOLFSSL *ssl, char *b, int n, void *ctx) {
    ssize_t r = send(*(int *)ctx, b, (size_t)n, 0);
    if (r >= 0) return (int)r;
    return errno == EAGAIN || errno == EWOULDBLOCK ? WOLFSSL_CBIO_ERR_WANT_WRITE : WOLFSSL_CBIO_ERR_GENERAL;
}

// wait_fd waits until the socket is ready or the deadline has passed.
static bool wait_fd(tls_conn *t, bool write) {
    int64_t left = t->deadline - now_ms();
    if (left <= 0) return false;
    fd_set f;
    FD_ZERO(&f);
    FD_SET(t->fd, &f);
    struct timeval tv = {.tv_sec = left / 1000, .tv_usec = left % 1000 * 1000};
    return select(t->fd + 1, write ? NULL : &f, write ? &f : NULL, NULL, &tv) > 0;
}

// again reports whether a wolfSSL call that returned r should be repeated.
static bool again(tls_conn *t, int r) {
    int e = wolfSSL_get_error(t->ssl, r);
    return (e == WOLFSSL_ERROR_WANT_READ || e == WOLFSSL_ERROR_WANT_WRITE) && wait_fd(t, e == WOLFSSL_ERROR_WANT_WRITE);
}

static int dial(tls_conn *t, const identity *id) {
    char port[6];
    snprintf(port, sizeof port, "%u", id->port);
    struct addrinfo hints = {.ai_family = AF_UNSPEC, .ai_socktype = SOCK_STREAM}, *all = NULL;
    if (getaddrinfo(id->host, port, &hints, &all) || !all) {
        ESP_LOGW(TAG, "the control node's name was not found");
        return -1;
    }
    int fd = -1;
    for (struct addrinfo *a = all; a && fd < 0; a = a->ai_next) {
        fd = socket(a->ai_family, SOCK_STREAM, 0);
        if (fd < 0) break;
        t->fd = fd;
        fcntl(fd, F_SETFL, fcntl(fd, F_GETFL, 0) | O_NONBLOCK);
        int problem = connect(fd, a->ai_addr, a->ai_addrlen) ? errno : 0;
        if (problem == EINPROGRESS) {
            socklen_t len = sizeof problem;
            if (!wait_fd(t, true) || getsockopt(fd, SOL_SOCKET, SO_ERROR, &problem, &len)) problem = ETIMEDOUT;
        }
        if (problem) {
            close(fd);
            fd = -1;
        }
    }
    freeaddrinfo(all);
    if (fd >= 0) {
        int one = 1;
        setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof one);
    }
    return fd;
}

// only_dates accepts a certificate whose only fault is its date. wolfSSL checks
// the signature first, and the name separately.
static int only_dates(int ok, WOLFSSL_X509_STORE_CTX *store) {
    return ok || store->error == ASN_BEFORE_DATE_E || store->error == ASN_AFTER_DATE_E;
}

void tls_close(tls_conn *t) {
    if (t->ssl) wolfSSL_free(t->ssl);
    if (t->ctx) wolfSSL_CTX_free(t->ctx);
    if (t->fd >= 0) close(t->fd);
    memset(t, 0, sizeof *t);
    t->fd = -1;
}

bool tls_open(tls_conn *t, const identity *id, trust how, bool sign_in) {
    memset(t, 0, sizeof *t);
    t->deadline = now_ms() + CONNECT_MS;
    t->fd = dial(t, id);
    if (t->fd < 0) {
        ESP_LOGW(TAG, "the control node does not answer");
        return false;
    }
    xSemaphoreTake(handshake, portMAX_DELAY);
    t->deadline = now_ms() + CONNECT_MS;
    int e = 0;
    bool ok = (t->ctx = wolfSSL_CTX_new(wolfTLSv1_3_client_method())) != NULL;
    if (ok && how == TRUST_NOBODY) wolfSSL_CTX_set_verify(t->ctx, WOLFSSL_VERIFY_NONE, NULL);
    if (ok && how != TRUST_NOBODY) {
        ok = wolfSSL_CTX_load_verify_buffer_ex(t->ctx, id->ca, id->ca_len, WOLFSSL_FILETYPE_ASN1, 0,
                 how == TRUST_ANY_DATE ? WOLFSSL_LOAD_FLAG_DATE_ERR_OKAY : 0) == WOLFSSL_SUCCESS;
        wolfSSL_CTX_set_verify(t->ctx, WOLFSSL_VERIFY_PEER, how == TRUST_ANY_DATE ? only_dates : NULL);
    }
    if (ok && sign_in)
        ok = wolfSSL_CTX_use_certificate_buffer(t->ctx, id->cert, id->cert_len, WOLFSSL_FILETYPE_ASN1) == WOLFSSL_SUCCESS &&
             wolfSSL_CTX_use_PrivateKey_buffer(t->ctx, id->key, id->key_len, WOLFSSL_FILETYPE_ASN1) == WOLFSSL_SUCCESS;
    if (ok) {
        wolfSSL_CTX_SetIORecv(t->ctx, io_recv);
        wolfSSL_CTX_SetIOSend(t->ctx, io_send);
        ok = (t->ssl = wolfSSL_new(t->ctx)) != NULL;
    }
    if (ok) {
        wolfSSL_SetIOReadCtx(t->ssl, &t->fd);
        wolfSSL_SetIOWriteCtx(t->ssl, &t->fd);
        ok = wolfSSL_UseSNI(t->ssl, WOLFSSL_SNI_HOST_NAME, SERVER_NAME, sizeof SERVER_NAME - 1) == WOLFSSL_SUCCESS &&
             (how == TRUST_NOBODY || wolfSSL_check_domain_name(t->ssl, SERVER_NAME) == WOLFSSL_SUCCESS);
    }
    if (ok) {
        do e = wolfSSL_connect(t->ssl);
        while (e != WOLFSSL_SUCCESS && again(t, e));
        ok = e == WOLFSSL_SUCCESS;
        e = wolfSSL_get_error(t->ssl, e);
    }
    xSemaphoreGive(handshake);
    if (!ok) {
        ESP_LOGW(TAG, "no secure connection to the control node (%d)", e);
        tls_close(t);
    }
    return ok;
}

bool tls_write_all(tls_conn *t, const void *b, size_t n) {
    int r;
    do r = wolfSSL_write(t->ssl, b, (int)n);
    while (r != (int)n && again(t, r));
    return r == (int)n;
}

static int read_some(tls_conn *t, void *b, size_t n) {
    int r;
    do r = wolfSSL_read(t->ssl, b, (int)n);
    while (r <= 0 && again(t, r));
    return r;
}

// header returns the value of a header in an HTTP head, or NULL.
static const char *header(const char *head, const char *name) {
    size_t n = strlen(name);
    for (const char *p = strstr(head, "\r\n"); p; p = strstr(p, "\r\n")) {
        p += 2;
        if (!strncasecmp(p, name, n) && p[n] == ':') return p + n + 1 + strspn(p + n + 1, " ");
    }
    return NULL;
}

int http_reply(tls_conn *t, char *body, size_t size, int64_t *date) {
    char head[700];
    size_t n = 0;
    // One byte at a time, so that nothing after the head is taken.
    while (n < 4 || memcmp(head + n - 4, "\r\n\r\n", 4)) {
        if (n >= sizeof head - 1 || read_some(t, head + n, 1) != 1) return -1;
        n++;
    }
    head[n] = 0;
    if (strncmp(head, "HTTP/1.1 ", 9)) return -1;
    int status = atoi(head + 9);
    const char *d = header(head, "Date"), *length = header(head, "Content-Length");
    if (date) *date = d ? lfm_http_date(d) : 0;
    if (!size) return status;
    size_t want = length ? strtoul(length, NULL, 10) : 0;
    if (want > size - 1) want = size - 1;
    for (n = 0; n < want;) {
        int r = read_some(t, body + n, want - n);
        if (r <= 0) return -1;
        n += (size_t)r;
    }
    body[n] = 0;
    return status;
}

bool clock_from_control(const identity *id) {
    static const char ask[] = "GET / HTTP/1.1\r\nHost: lfm\r\nConnection: close\r\n\r\n";
    tls_conn t;
    int64_t date = 0;
    if (!tls_open(&t, id, TRUST_ANY_DATE, false)) return false;
    bool ok = tls_write_all(&t, ask, sizeof ask - 1) && http_reply(&t, NULL, 0, &date) > 0 && date && clock_set(date);
    tls_close(&t);
    return ok;
}

// ---- WebSocket

bool ws_open(websocket *w, const identity *id, const char *path) {
    memset(w, 0, sizeof *w);
    w->t.fd = -1;
    if (!tls_open(&w->t, id, TRUST_CA, true)) return false;
    char b[400];
    int n = snprintf(b, sizeof b,
        "GET %s HTTP/1.1\r\nHost: lfm\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\n"
        "Sec-WebSocket-Key: AAECAwQFBgcICQoLDA0ODw==\r\n\r\n", path);
    int status = n < (int)sizeof b && tls_write_all(&w->t, b, (size_t)n) ? http_reply(&w->t, NULL, 0, NULL) : -1;
    if (status == 101) return true;
    if (status == 403) ESP_LOGW(TAG, "the control node does not accept this node; it may have been replaced");
    else if (status == 404) ESP_LOGW(TAG, "the control node is too old for this node; update the control node first");
    else ESP_LOGW(TAG, "the control node answered %d", status);
    ws_close(w);
    return false;
}

void ws_close(websocket *w) { tls_close(&w->t); }

static void put_out(websocket *w, const uint8_t *b, size_t n, const uint8_t *mask) {
    for (size_t i = 0; i < n; i++)
        w->out[(w->out_at + w->out_len++) % sizeof w->out] = mask ? b[i] ^ mask[i & 3] : b[i];
}

bool ws_send(websocket *w, int kind, const void *b, size_t n) {
    uint8_t head[8];
    size_t h = 0;
    if (n > 65535 || w->out_len + n + sizeof head > sizeof w->out) return false;
    head[h++] = (uint8_t)(0x80 | kind);
    if (n < 126) {
        head[h++] = (uint8_t)(0x80 | n);
    } else {
        head[h++] = 0x80 | 126;
        head[h++] = (uint8_t)(n >> 8);
        head[h++] = (uint8_t)n;
    }
    esp_fill_random(head + h, 4);
    put_out(w, head, h + 4, NULL);
    put_out(w, b, n, head + h);
    return true;
}

bool ws_pump(websocket *w) {
    while (w->chunk_len || w->out_len) {
        if (!w->chunk_len) {
            // wolfSSL must be given the same bytes again after a wait, so they
            // are kept apart.
            while (w->out_len && w->chunk_len < sizeof w->chunk) {
                w->chunk[w->chunk_len++] = w->out[w->out_at];
                w->out_at = (w->out_at + 1) % sizeof w->out;
                w->out_len--;
            }
            w->stuck_since = now_ms();
        }
        int r = wolfSSL_write(w->t.ssl, w->chunk, (int)w->chunk_len);
        if (r != (int)w->chunk_len) {
            int e = wolfSSL_get_error(w->t.ssl, r);
            if (e != WOLFSSL_ERROR_WANT_WRITE && e != WOLFSSL_ERROR_WANT_READ) return false;
            return now_ms() - w->stuck_since < LFM_DEAD_BESIDE_UDP_MS;
        }
        w->chunk_len = 0;
    }
    return true;
}

int ws_read(websocket *w, uint8_t *msg, size_t *n) {
    for (;;) {
        size_t head = 2, size = 0;
        bool whole = false;
        if (w->in_len >= 2) {
            // Servers never mask, and ours never splits a message.
            if (!(w->in[0] & 0x80) || w->in[0] & 0x70 || w->in[1] & 0x80) return WS_LOST;
            size = w->in[1] & 127;
            if (size == 127) return WS_LOST;
            if (size == 126) head = 4;
            whole = w->in_len >= head;
            if (whole && head == 4) size = (size_t)w->in[2] << 8 | w->in[3];
            if (size > WS_MAX) return WS_LOST;
            whole = whole && w->in_len >= head + size;
        }
        if (whole) {
            int kind = w->in[0] & 15;
            memcpy(msg, w->in + head, size);
            msg[size] = 0;
            *n = size;
            w->in_len -= head + size;
            memmove(w->in, w->in + head + size, w->in_len);
            if (kind == 8) return WS_LOST;
            if (kind == 9) ws_send(w, 10, msg, size); // ping
            return kind == WS_TEXT || kind == WS_BINARY ? kind : WS_OTHER;
        }
        int r = wolfSSL_read(w->t.ssl, w->in + w->in_len, (int)(sizeof w->in - w->in_len));
        if (r <= 0) {
            int e = wolfSSL_get_error(w->t.ssl, r);
            return e == WOLFSSL_ERROR_WANT_READ || e == WOLFSSL_ERROR_WANT_WRITE ? WS_NONE : WS_LOST;
        }
        w->in_len += (size_t)r;
    }
}

// ---- Trying again

void backoff_start(backoff *b) { b->started = now_ms(); }

void backoff_wait(backoff *b) {
    if (!b->wait || now_ms() - b->started > 60000) b->wait = 1000;
    // A random part keeps many nodes from reconnecting at the same moment.
    vTaskDelay(pdMS_TO_TICKS((uint32_t)b->wait / 2 + esp_random() % (uint32_t)b->wait));
    b->wait = b->wait * 2 > 15000 ? 15000 : b->wait * 2;
}
