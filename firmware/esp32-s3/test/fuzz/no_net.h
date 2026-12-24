// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Stands in for net.c in the targets that need no network. Nothing arrives, and
// whatever is sent is only checked.
#include <assert.h>
#include <stdlib.h>
#include <string.h>

#include "node.h"

bool ws_open(websocket *w, const identity *id, const char *path) { return false; }
void ws_close(websocket *w) {}
bool ws_send(websocket *w, int kind, const void *b, size_t n) {
    // Reads all of it, for the memory checker.
    uint8_t *copy = malloc(n + 1);
    memcpy(copy, b, n);
    free(copy);
    return true;
}
bool ws_pump(websocket *w) { return true; }
int ws_read(websocket *w, uint8_t *msg, size_t *n) { return WS_OTHER; }
bool net_wait(int ms) { return true; }
void backoff_start(backoff *b) {}
void backoff_wait(backoff *b) {}
