// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <string.h>

#include "lfm_core.h"

// Deeper messages are damaged or not from a control node.
#define MAX_DEPTH 16

static const char *space(const char *p) {
    while (*p == ' ' || *p == '\t' || *p == '\n' || *p == '\r') p++;
    return p;
}

// after_string returns what follows the text that starts at p.
static const char *after_string(const char *p) {
    if (*p != '"') return NULL;
    for (p++; *p != '"'; p++) {
        if (*p == '\\') p++;
        if (!*p) return NULL;
    }
    return p + 1;
}

// after_value returns what follows any value.
static const char *after_value(const char *p, int depth) {
    p = space(p);
    if (*p == '"') return after_string(p);
    if (*p != '{' && *p != '[') {
        const char *start = p;
        while (*p && !strchr(",]} \t\n\r", *p)) p++;
        return p == start ? NULL : p;
    }
    if (depth >= MAX_DEPTH) return NULL;
    char close = *p == '{' ? '}' : ']';
    p = space(p + 1);
    if (*p == close) return p + 1;
    for (;;) {
        if (close == '}') {
            if (!(p = after_string(space(p)))) return NULL;
            p = space(p);
            if (*p++ != ':') return NULL;
        }
        if (!(p = after_value(p, depth + 1))) return NULL;
        p = space(p);
        if (*p == close) return p + 1;
        if (*p++ != ',') return NULL;
    }
}

const char *lfm_json_get(const char *json, const char *field) {
    if (!json) return NULL;
    size_t n = strlen(field);
    const char *p = space(json);
    if (*p++ != '{') return NULL;
    for (;;) {
        p = space(p);
        const char *name = p + 1;
        if (!(p = after_string(p))) return NULL;
        bool found = (size_t)(p - 1 - name) == n && !memcmp(name, field, n);
        p = space(p);
        if (*p++ != ':') return NULL;
        p = space(p);
        const char *value = p;
        if (!(p = after_value(p, 0))) return NULL;
        if (found) return value;
        p = space(p);
        if (*p++ != ',') return NULL;
    }
}

const char *lfm_json_item(const char *json, int n) {
    if (!json) return NULL;
    const char *p = space(json);
    if (*p++ != '[') return NULL;
    p = space(p);
    if (*p == ']') return NULL;
    for (;; n--) {
        p = space(p);
        const char *value = p;
        if (!(p = after_value(p, 0))) return NULL;
        if (n == 0) return value;
        p = space(p);
        if (*p++ != ',') return NULL;
    }
}

uint64_t lfm_json_u64(const char *value, bool *ok) {
    uint64_t v = 0;
    bool good = value && *value >= '0' && *value <= '9';
    for (; good && *value >= '0' && *value <= '9'; value++) {
        uint64_t d = (uint64_t)(*value - '0');
        if (v > (UINT64_MAX - d) / 10) good = false;
        else v = v * 10 + d;
    }
    if (good && *value && !strchr(",]} \t\n\r", *value)) good = false;
    if (ok) *ok = good;
    return good ? v : 0;
}

bool lfm_json_true(const char *value) { return value && !strncmp(value, "true", 4); }

static int hex4(const char *p) {
    int v = 0;
    for (int i = 0; i < 4; i++) {
        char c = p[i];
        int d = c >= '0' && c <= '9' ? c - '0' : c >= 'a' && c <= 'f' ? c - 'a' + 10 : c >= 'A' && c <= 'F' ? c - 'A' + 10 : -1;
        if (d < 0) return -1;
        v = v << 4 | d;
    }
    return v;
}

int lfm_json_string(const char *value, char *out, size_t size) {
    if (size) out[0] = 0;
    if (!value || *value != '"' || !size) return -1;
    size_t n = 0;
    for (const char *p = value + 1; *p != '"'; p++) {
        char c = *p;
        if (!c) goto bad;
        if (c == '\\') {
            c = *++p;
            const char *from = "\"\\/bfnrt", *to = "\"\\/\b\f\n\r\t", *at;
            if (c == 'u') {
                // Go writes only <, > and & this way in what we read.
                int v = hex4(p + 1);
                if (v <= 0 || v > 127) goto bad;
                c = (char)v;
                p += 4;
            } else if (c && (at = strchr(from, c))) {
                c = to[at - from];
            } else {
                goto bad;
            }
        }
        if (n + 1 >= size) goto bad;
        out[n++] = c;
    }
    out[n] = 0;
    return (int)n;
bad:
    out[0] = 0;
    return -1;
}

int lfm_json_quote(const char *s, char *out, size_t size) {
    static const char hex[] = "0123456789abcdef";
    size_t n = 0;
    if (size < 3) return -1;
    out[n++] = '"';
    for (; *s; s++) {
        unsigned char c = (unsigned char)*s;
        if (n + 8 > size) return -1;
        if (c == '"' || c == '\\') {
            out[n++] = '\\';
            out[n++] = (char)c;
        } else if (c < 32) {
            memcpy(out + n, "\\u00", 4);
            out[n + 4] = hex[c >> 4];
            out[n + 5] = hex[c & 15];
            n += 6;
        } else {
            out[n++] = (char)c;
        }
    }
    if (n + 2 > size) return -1;
    out[n++] = '"';
    out[n] = 0;
    return (int)n;
}

int lfm_base64(const char *s, size_t n, bool url, uint8_t *out, size_t size) {
    while (n > 0 && s[n - 1] == '=') n--;
    if (n % 4 == 1) return -1;
    uint32_t v = 0;
    size_t bits = 0, o = 0;
    for (size_t i = 0; i < n; i++) {
        char c = s[i];
        int d;
        if (c >= 'A' && c <= 'Z') d = c - 'A';
        else if (c >= 'a' && c <= 'z') d = c - 'a' + 26;
        else if (c >= '0' && c <= '9') d = c - '0' + 52;
        else if (c == (url ? '-' : '+')) d = 62;
        else if (c == (url ? '_' : '/')) d = 63;
        else return -1;
        v = v << 6 | (uint32_t)d;
        bits += 6;
        if (bits >= 8) {
            bits -= 8;
            if (o >= size) return -1;
            out[o++] = (uint8_t)(v >> bits);
        }
    }
    return (int)o;
}

int lfm_json_bytes(const char *value, uint8_t *out, size_t size) {
    if (!value || *value != '"') return -1;
    const char *end = strchr(value + 1, '"'); // base64 has nothing to escape
    return end ? lfm_base64(value + 1, (size_t)(end - value - 1), false, out, size) : -1;
}
