// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <string.h>

#include "lfm_core.h"

// The rules are those of internal/node/keyer.go: transmit only while fresh
// beats arrive, only while the card answers, and never longer than the time-out
// timer allows. Change both together.

void lfm_keyer_init(lfm_keyer *k, int64_t max_tx_ms) {
    memset(k, 0, sizeof *k);
    k->max_tx = max_tx_ms;
}

void lfm_keyer_frame(lfm_keyer *k, int64_t now) {
    k->heard = now;
    k->has_heard = true;
}

uint64_t lfm_keyer_tick(lfm_keyer *k, int64_t now) {
    k->tick++;
    k->sent[k->tick % LFM_TICKS].tick = k->tick;
    k->sent[k->tick % LFM_TICKS].at = now;
    return k->tick;
}

static void release(lfm_keyer *k, lfm_why why) {
    if (!k->spurt) return;
    k->spurt = 0;
    k->why = why;
}

static bool silent(const lfm_keyer *k, int64_t now) {
    return !k->has_heard || now - k->heard > LFM_MAX_SILENCE_MS;
}

void lfm_keyer_beat(lfm_keyer *k, uint64_t tick, uint64_t spurt, uint64_t n, bool card_ok, int64_t now) {
    if (n) {
        // A later beat has already told what to do. If it said to transmit,
        // only beats after it can keep that going.
        if (n <= k->beats) return;
        k->beats = n;
    }
    if (!spurt) {
        // Releasing is allowed however old the tick is.
        release(k, LFM_RELEASED);
        return;
    }
    bool known = tick && k->sent[tick % LFM_TICKS].tick == tick;
    int64_t at = k->sent[tick % LFM_TICKS].at;
    if (!known || now - at > LFM_MAX_AGE_MS || spurt == k->blocked || silent(k, now)) return;
    k->fresh = at;
    if (!k->spurt) {
        if (!card_ok) return;
        k->keyed_at = now;
    }
    // The time-out timer keeps running when one talker directly follows
    // another, because it also protects the transmitter from overheating.
    k->spurt = spurt;
}

uint64_t lfm_keyer_check(lfm_keyer *k, bool card_ok, int64_t now) {
    if (!k->spurt) return 0;
    if (now - k->keyed_at > k->max_tx) {
        k->blocked = k->spurt;
        release(k, LFM_TIMED_OUT);
        return k->blocked;
    }
    if (now - k->fresh > LFM_MAX_AGE_MS) {
        release(k, LFM_NO_BEAT);
    } else if (silent(k, now)) {
        k->blocked = k->spurt;
        release(k, LFM_CARD_SILENT);
    } else if (!card_ok) {
        // The card was lost and may be back. This talk spurt stays off the
        // air; the next one keys the radio again.
        k->blocked = k->spurt;
        release(k, LFM_CARD_LOST);
    }
    return 0;
}

void lfm_keyer_drop(lfm_keyer *k) {
    release(k, LFM_LINK_LOST);
    k->beats = 0;
}
