// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package auth

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Passkeys follow the W3C standard WebAuthn. This is the small part of it that
// LFMconnect needs. Browsers give the public key in a common format, so there is
// no need to read CBOR. The maker's attestation is not asked for: a manager
// adds a passkey while signed in, and may choose any kind.

// PasskeyAnswer is what a browser returns when somebody uses a passkey.
type PasskeyAnswer struct {
	ID         []byte `json:"id"`
	AuthData   []byte `json:"authData"`
	ClientData []byte `json:"clientData"`
	Signature  []byte `json:"signature"`
}

var errPasskey = errors.New("the passkey was not accepted")

// Bits in the authenticator data.
const (
	userPresent  = 0x01
	userVerified = 0x04 // by a PIN, a fingerprint or the like
	newPasskey   = 0x40
)

// authHeader is the part of the authenticator data that is always there: the
// hash of the domain, the flags and a counter.
const authHeader = 32 + 1 + 4

// ParsePasskeyKey reads a passkey's public key. It refuses the kinds that
// CheckPasskey does not know.
func ParsePasskeyKey(der []byte) (crypto.PublicKey, error) {
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errPasskey
	}
	switch k := k.(type) {
	case *ecdsa.PublicKey:
		if k.Curve == elliptic.P256() {
			return k, nil
		}
	case *rsa.PublicKey:
		if k.N.BitLen() >= 2048 && k.N.BitLen() <= 8192 {
			return k, nil
		}
	case ed25519.PublicKey:
		return k, nil
	}
	return nil, errPasskey
}

// CheckPasskey checks that the holder of a passkey answered this challenge, for
// this domain, and showed who they are with a PIN, a fingerprint or the like.
// The caller checks the origin, see PasskeyOrigin.
func CheckPasskey(keyDER []byte, domain string, challenge []byte, a PasskeyAnswer) error {
	key, err := ParsePasskeyKey(keyDER)
	if err != nil {
		return err
	}
	if err := checkClientData(a.ClientData, "webauthn.get", challenge); err != nil {
		return err
	}
	if err := checkAuthData(a.AuthData, domain, userPresent|userVerified); err != nil {
		return err
	}
	client := sha256.Sum256(a.ClientData)
	signed := append(bytes.Clone(a.AuthData), client[:]...)
	digest := sha256.Sum256(signed)
	ok := false
	switch k := key.(type) {
	case *ecdsa.PublicKey:
		ok = ecdsa.VerifyASN1(k, digest[:], a.Signature)
	case *rsa.PublicKey:
		ok = rsa.VerifyPKCS1v15(k, crypto.SHA256, digest[:], a.Signature) == nil
	case ed25519.PublicKey:
		ok = ed25519.Verify(k, signed, a.Signature)
	}
	if !ok {
		return errPasskey
	}
	return nil
}

// CheckNewPasskey checks the answer to a request for a new passkey, and that it
// is about the passkey with this ID.
func CheckNewPasskey(id []byte, domain string, challenge, authData, clientData []byte) error {
	if err := checkClientData(clientData, "webauthn.create", challenge); err != nil {
		return err
	}
	if err := checkAuthData(authData, domain, userPresent|userVerified|newPasskey); err != nil {
		return err
	}
	const aaguid = 16
	rest := authData[authHeader:]
	if len(rest) < aaguid+2 {
		return errPasskey
	}
	n := int(binary.BigEndian.Uint16(rest[aaguid:]))
	if rest = rest[aaguid+2:]; len(rest) < n || n == 0 || !bytes.Equal(rest[:n], id) {
		return errPasskey
	}
	return nil
}

type clientData struct {
	Type        string `json:"type"`
	Challenge   string `json:"challenge"`
	Origin      string `json:"origin"`
	CrossOrigin bool   `json:"crossOrigin"`
}

func checkClientData(b []byte, kind string, challenge []byte) error {
	var c clientData
	if json.Unmarshal(b, &c) != nil || c.Type != kind || c.CrossOrigin {
		return errPasskey
	}
	got, err := base64.RawURLEncoding.DecodeString(c.Challenge)
	if err != nil || len(challenge) == 0 || subtle.ConstantTimeCompare(got, challenge) != 1 {
		return errPasskey
	}
	return nil
}

func checkAuthData(b []byte, domain string, flags byte) error {
	want := sha256.Sum256([]byte(domain))
	if len(b) < authHeader || !bytes.Equal(b[:32], want[:]) || b[32]&flags != flags {
		return errPasskey
	}
	return nil
}

// PasskeyOrigin returns the host name of the page that used a passkey, or "" if
// it was not a page on HTTPS.
func PasskeyOrigin(clientJSON []byte) string {
	var c clientData
	if json.Unmarshal(clientJSON, &c) != nil {
		return ""
	}
	u, err := url.Parse(c.Origin)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// ChallengeLife is how long a user has for using a passkey.
const ChallengeLife = 5 * time.Minute

// Challenges makes challenges that work once, for one purpose. They need no
// memory until they are used, so asking for many of them does no harm.
type Challenges struct {
	key  []byte
	mu   sync.Mutex
	used map[string]time.Time
}

// NewChallenges returns an empty set. Its challenges do not survive a restart.
func NewChallenges() *Challenges {
	return &Challenges{key: RandomToken(32), used: map[string]time.Time{}}
}

// New makes a challenge. purpose must hold everything that the answer decides.
func (c *Challenges) New(purpose string, now time.Time) []byte {
	b := binary.BigEndian.AppendUint64(RandomToken(16), uint64(now.Add(ChallengeLife).Unix())) //nolint:gosec // after 1970
	return append(b, c.mac(b, purpose)...)
}

func (c *Challenges) mac(b []byte, purpose string) []byte {
	m := hmac.New(sha256.New, c.key)
	_, _ = m.Write(b)
	_, _ = m.Write([]byte(purpose))
	return m.Sum(nil)
}

// Take returns the challenge that a browser answered, and uses it up. It
// returns nil if the challenge was not made here for this purpose, is too old,
// or has been used.
func (c *Challenges) Take(clientJSON []byte, purpose string, now time.Time) []byte {
	var d clientData
	if json.Unmarshal(clientJSON, &d) != nil {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(d.Challenge)
	if err != nil || len(b) != 16+8+32 || !hmac.Equal(b[24:], c.mac(b[:24], purpose)) {
		return nil
	}
	until := time.Unix(int64(binary.BigEndian.Uint64(b[16:])), 0) //nolint:gosec // made by New
	if now.After(until) {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, t := range c.used {
		if now.After(t) {
			delete(c.used, k)
		}
	}
	if _, used := c.used[string(b)]; used {
		return nil
	}
	c.used[string(b)] = until
	return b
}
