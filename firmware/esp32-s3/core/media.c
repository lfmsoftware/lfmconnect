// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <string.h>

#include "lfm_core.h"

enum { FLAG_HEARS = 1, FLAG_AUDIO = 2 };

static uint8_t *put(uint8_t *b, const uint8_t *end, uint64_t v) {
    do {
        if (!b || b >= end) return NULL;
        *b++ = (uint8_t)(v | (v > 127 ? 128 : 0));
        v >>= 7;
    } while (v);
    return b;
}

int lfm_packet_encode(const lfm_packet *p, uint8_t *out, size_t size) {
    const uint8_t *end = out + size;
    uint8_t *b = out;
    if (!size) return -1;
    *b++ = (uint8_t)((p->hears ? FLAG_HEARS : 0) | (p->has_audio ? FLAG_AUDIO : 0));
    b = put(b, end, p->tick);
    b = put(b, end, p->beat);
    b = put(b, end, p->spurt);
    if (p->has_audio) {
        b = put(b, end, p->seq);
        b = put(b, end, p->opus_len);
        if (!b || (size_t)(end - b) < p->opus_len || (size_t)(end - b) - p->opus_len < p->earlier_len) return -1;
        memcpy(b, p->opus, p->opus_len);
        b += p->opus_len;
        if (p->earlier_len) memcpy(b, p->earlier, p->earlier_len);
        b += p->earlier_len;
    }
    return b ? (int)(b - out) : -1;
}

// take reads a number as Go's binary.Uvarint does.
static uint64_t take(const uint8_t **p, const uint8_t *end, bool *ok) {
    uint64_t v = 0;
    for (int i = 0; *ok && i < 10 && *p < end; i++) {
        uint8_t c = *(*p)++;
        if (i == 9 && c > 1) break;
        v |= (uint64_t)(c & 127) << (7 * i);
        if (c < 128) return v;
    }
    *ok = false;
    return 0;
}

bool lfm_packet_decode(const uint8_t *b, size_t n, lfm_packet *p) {
    memset(p, 0, sizeof *p);
    if (!n) return false;
    const uint8_t *q = b + 1, *end = b + n;
    bool ok = true;
    p->hears = b[0] & FLAG_HEARS;
    p->tick = take(&q, end, &ok);
    p->beat = take(&q, end, &ok);
    p->spurt = take(&q, end, &ok);
    if (b[0] & FLAG_AUDIO) {
        uint64_t seq = take(&q, end, &ok), size = take(&q, end, &ok);
        if (!ok || seq > UINT32_MAX || !size || size > (size_t)(end - q)) return false;
        p->has_audio = true;
        p->seq = (uint32_t)seq;
        p->opus = q;
        p->opus_len = (size_t)size;
        p->earlier = q + size;
        p->earlier_len = (size_t)(end - p->earlier);
    }
    return ok;
}

bool lfm_window_accept(lfm_window *w, uint64_t counter, bool *newest) {
    *newest = counter > w->newest;
    if (*newest) {
        uint64_t step = counter - w->newest;
        w->seen = step < 64 ? w->seen << step | 1 : 1;
        w->newest = counter;
        return true;
    }
    uint64_t back = w->newest - counter;
    if (back >= 64 || w->seen >> back & 1) return false;
    w->seen |= UINT64_C(1) << back;
    return true;
}

bool lfm_framer_next(lfm_framer *f, uint64_t spurt, const uint8_t *opus, size_t n, lfm_packet *p) {
    memset(p, 0, sizeof *p);
    if (n > LFM_MAX_OPUS) n = 0;
    if (spurt != f->spurt) {
        memset(f, 0, sizeof *f);
        f->spurt = spurt;
    }
    // The copy is of the packet before the last one.
    unsigned slot = f->seq % 2;
    p->spurt = spurt;
    p->seq = f->seq++;
    p->has_audio = n > 0;
    p->opus = opus;
    p->opus_len = n;
    p->earlier = f->copy;
    p->earlier_len = f->last[slot].n;
    memcpy(f->copy, f->last[slot].d, p->earlier_len);
    if (n) memcpy(f->last[slot].d, opus, n);
    f->last[slot].n = n;
    return n > 0;
}

// Speech is waited for this long. Its copy comes 40 ms after it, which is 20 ms
// after the gap is noticed.
#define SORT_WAIT_MS 45
#define MAX_LOST 3

static void hold(lfm_sorter *s, uint32_t seq, const uint8_t *d, size_t n) {
    if (!n || n > LFM_MAX_OPUS || seq < s->next) return;
    int place = -1;
    for (int i = 0; i < LFM_HELD; i++) {
        if (s->held[i].used && s->held[i].seq == seq) return;
        if (!s->held[i].used && place < 0) place = i;
    }
    if (place < 0) return;
    s->held[place].used = true;
    s->held[place].seq = seq;
    s->held[place].n = n;
    memcpy(s->held[place].d, d, n);
}

void lfm_sorter_push(lfm_sorter *s, const lfm_packet *p) {
    if (!p->has_audio) return;
    if (!s->started || p->spurt != s->spurt) {
        memset(s, 0, sizeof *s);
        s->started = true;
        s->spurt = p->spurt;
    }
    hold(s, p->seq, p->opus, p->opus_len);
    if (p->seq >= 2) hold(s, p->seq - 2, p->earlier, p->earlier_len);
}

lfm_pop lfm_sorter_pop(lfm_sorter *s, int64_t now, uint8_t *out, size_t *n) {
    *n = 0;
    if (s->lost) {
        s->lost--;
        return LFM_LOST;
    }
    uint32_t first = UINT32_MAX;
    bool any = false;
    for (int i = 0; i < LFM_HELD; i++) {
        if (!s->held[i].used) continue;
        if (s->held[i].seq == s->next) {
            *n = s->held[i].n;
            memcpy(out, s->held[i].d, *n);
            s->held[i].used = false;
            s->next++;
            s->waiting = false;
            return LFM_SPEECH;
        }
        any = true;
        if (s->held[i].seq < first) first = s->held[i].seq;
    }
    if (!any) return LFM_NOTHING;
    if (!s->waiting) {
        s->waiting = true;
        s->since = now;
    }
    if (now - s->since < SORT_WAIT_MS) return LFM_NOTHING;
    uint32_t gap = first - s->next;
    s->lost = (gap < MAX_LOST ? gap : MAX_LOST) - 1;
    s->next = first;
    s->waiting = false;
    return LFM_LOST;
}
