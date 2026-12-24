// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "lfm_core.h"

bool lfm_parse_address(const char *address, char *host, size_t size, uint16_t *port) {
    const char *colon = strrchr(address, ':');
    if (!colon || colon == address) return false;
    char *end;
    long v = strtol(colon + 1, &end, 10);
    if (end == colon + 1 || *end || v < 1 || v > 65535) return false;
    const char *from = address;
    size_t n = (size_t)(colon - address);
    if (from[0] == '[') {
        if (n < 3 || from[n - 1] != ']') return false;
        from++;
        n -= 2;
    }
    if (n >= size) return false;
    memcpy(host, from, n);
    host[n] = 0;
    *port = (uint16_t)v;
    return true;
}

bool lfm_parse_enrolment(const char *code, lfm_enrolment *e) {
    static const char prefix[] = "lfm1.";
    char json[768], address[160];
    memset(e, 0, sizeof *e);
    code += strspn(code, " \t\r\n");
    if (strncmp(code, prefix, sizeof prefix - 1)) return false;
    code += sizeof prefix - 1;
    int n = lfm_base64(code, strcspn(code, " \t\r\n"), true, (uint8_t *)json, sizeof json - 1);
    if (n < 0) return false;
    json[n] = 0;
    uint8_t token[96];
    bool ok;
    e->expires = (int64_t)lfm_json_u64(lfm_json_get(json, "e"), &ok);
    return ok && lfm_json_string(lfm_json_get(json, "a"), address, sizeof address) > 0 &&
           lfm_parse_address(address, e->host, sizeof e->host, &e->port) &&
           lfm_json_bytes(lfm_json_get(json, "c"), e->ca_hash, sizeof e->ca_hash) == 32 &&
           lfm_json_string(lfm_json_get(json, "r"), e->node_id, sizeof e->node_id) > 0 &&
           lfm_json_string(lfm_json_get(json, "t"), e->token, sizeof e->token) > 0 &&
           lfm_json_bytes(lfm_json_get(json, "t"), token, sizeof token) > 0;
}

int64_t lfm_http_date(const char *s) {
    static const char months[] = "JanFebMarAprMayJunJulAugSepOctNovDec";
    int d, y, h, m, sec;
    char mon[4], zone[4];
    if (sscanf(s, "%*3s, %2d %3s %4d %2d:%2d:%2d %3s", &d, mon, &y, &h, &m, &sec, zone) != 7 || strcmp(zone, "GMT")) return 0;
    const char *at = strstr(months, mon);
    if (!at || strlen(mon) != 3 || (at - months) % 3 || y < 2026 || d < 1 || d > 31 || h < 0 || h > 23 || m < 0 || m > 59 || sec < 0 || sec > 60) return 0;
    int month = (int)(at - months) / 3 + 1;
    // Days since 1970, counting years from March so that leap days come last.
    if (month <= 2) y--;
    int64_t yoe = y % 400, doy = (153 * (month > 2 ? month - 3 : month + 9) + 2) / 5 + d - 1;
    int64_t days = (int64_t)(y / 400) * 146097 + yoe * 365 + yoe / 4 - yoe / 100 + doy - 719468;
    return days * 86400 + h * 3600 + m * 60 + sec;
}
