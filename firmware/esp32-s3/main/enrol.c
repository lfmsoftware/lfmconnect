// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

#include <string.h>
#include <time.h>

#include "node.h"
#include "wolfssl/wolfcrypt/settings.h"
#include "wolfssl/ssl.h"
#include "wolfssl/wolfcrypt/asn.h"
#include "wolfssl/wolfcrypt/asn_public.h"
#include "wolfssl/wolfcrypt/coding.h"
#include "wolfssl/wolfcrypt/ed25519.h"
#include "wolfssl/wolfcrypt/sha256.h"

static const char TAG[] = "enrol";

// find_ca looks for the CA that the code names among the certificates of
// whoever answers. Nothing secret has been sent yet.
static bool find_ca(identity *id, const uint8_t hash[32]) {
    tls_conn t;
    if (!tls_open(&t, id, TRUST_NOBODY, false)) return false;
    WOLFSSL_X509_CHAIN *chain = wolfSSL_get_peer_chain(t.ssl);
    for (int i = 0; i < wolfSSL_get_chain_count(chain); i++) {
        const uint8_t *der = wolfSSL_get_chain_cert(chain, i);
        int n = wolfSSL_get_chain_length(chain, i);
        uint8_t h[32];
        wc_Sha256 s;
        if (n <= 0 || n > (int)sizeof id->ca || wc_InitSha256(&s) || wc_Sha256Update(&s, der, (word32)n) || wc_Sha256Final(&s, h)) continue;
        if (!memcmp(h, hash, 32)) {
            memcpy(id->ca, der, (size_t)n);
            id->ca_len = (uint16_t)n;
        }
    }
    tls_close(&t);
    return id->ca_len > 0;
}

// make_request makes the node's key and a request to certify it, in base64.
static bool make_request(identity *id, uint8_t public[32], char *out, word32 size) {
    static Cert request;
    static uint8_t der[512];
    WC_RNG rng;
    ed25519_key key;
    word32 public_len = 32;
    if (wc_InitRng(&rng)) return false;
    bool ok = !wc_ed25519_init(&key) && !wc_ed25519_make_key(&rng, ED25519_KEY_SIZE, &key);
    int n = ok ? wc_Ed25519KeyToDer(&key, id->key, sizeof id->key) : -1;
    ok = n > 0 && !wc_ed25519_export_public(&key, public, &public_len) && !wc_InitCert(&request);
    id->key_len = ok ? (uint16_t)n : 0;
    if (ok) {
        request.sigType = CTC_ED25519;
        strcpy(request.subject.commonName, "node");
        ok = wc_MakeCertReq_ex(&request, der, sizeof der, ED25519_TYPE, &key) > 0;
    }
    n = ok ? wc_SignCert_ex(request.bodySz, request.sigType, der, sizeof der, ED25519_TYPE, &key, &rng) : -1;
    size--;
    ok = n > 0 && !Base64_Encode_NoNl(der, (word32)n, (byte *)out, &size);
    if (ok) out[size] = 0;
    wc_ed25519_free(&key);
    wc_FreeRng(&rng);
    return ok;
}

// is_for reports whether the certificate belongs to the key.
static bool is_for(const identity *id, const uint8_t public[32]) {
    DecodedCert c;
    wc_InitDecodedCert(&c, id->cert, id->cert_len, NULL);
    bool ok = !wc_ParseCert(&c, CERT_TYPE, NO_VERIFY, NULL) && c.pubKeySize == 32 && !memcmp(c.publicKey, public, 32);
    wc_FreeDecodedCert(&c);
    return ok;
}

bool enrol(const char *code, char *problem, size_t size) {
    static lfm_enrolment e;
    static identity id;
    static char csr[700], body[1800], head[160];
    uint8_t public[32];
#define FAIL(...) do { snprintf(problem, size, __VA_ARGS__); return false; } while (0)
    memset(&id, 0, sizeof id);
    if (!lfm_parse_enrolment(code, &e)) FAIL("the enrolment code is damaged or incomplete");
    strcpy(id.host, e.host);
    strcpy(id.node_id, e.node_id);
    id.port = e.port;
    if (!find_ca(&id, e.ca_hash)) FAIL("the control node does not answer, or it is not the one that the code was made for");
    if (!clock_from_control(&id)) FAIL("could not get the time from the control node");
    if (time(NULL) > e.expires) FAIL("the enrolment code has expired; ask for a new one");
    if (!make_request(&id, public, csr, sizeof csr)) FAIL("could not make a key");

    char node[140];
    if (lfm_json_quote(e.node_id, node, sizeof node) < 0) FAIL("the enrolment code is damaged or incomplete");
    int n = snprintf(body, sizeof body, "{\"radioId\":%s,\"token\":\"%s\",\"csr\":\"%s\"}", node, e.token, csr);
    int h = snprintf(head, sizeof head, "POST /v1/enrol HTTP/1.1\r\nHost: lfm\r\nConnection: close\r\nContent-Length: %d\r\n\r\n", n);
    if (n >= (int)sizeof body) FAIL("the enrolment code is damaged or incomplete");
    tls_conn t;
    // The token goes only to a control node that has shown the right CA.
    if (!tls_open(&t, &id, TRUST_CA, false)) FAIL("could not reach the control node");
    int status = tls_write_all(&t, head, (size_t)h) && tls_write_all(&t, body, (size_t)n) ? http_reply(&t, body, sizeof body, NULL) : -1;
    tls_close(&t);
    if (status != 200) {
        body[strcspn(body, "\r\n")] = 0;
        FAIL("the control node refused: %s", status < 0 ? "no answer" : body);
    }
    n = lfm_json_bytes(lfm_json_get(body, "certificate"), id.cert, sizeof id.cert);
    id.cert_len = n > 0 ? (uint16_t)n : 0;
    if (!id.cert_len || !is_for(&id, public)) FAIL("the control node returned a certificate for another key");
    if (!identity_save(&id)) FAIL("could not save the identity");
    ESP_LOGI(TAG, "enrolled");
    return true;
}
