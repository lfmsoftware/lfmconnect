// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package auth checks passwords and one-time codes and keeps sign-in sessions.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 6238 authenticator apps use HMAC-SHA-1
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters, from the second recommended option in RFC 9106.
const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
)

// MinPassword is the shortest password allowed.
const MinPassword = 12

// hashing lets one password check run at a time. Each one uses 64 MB of memory
// and several processors, which the audio needs too.
var hashing = make(chan struct{}, 1)

// RandomToken returns n random bytes.
func RandomToken(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand never fails
	return b
}

// Hash returns the SHA-256 of a random token, for storing it safely.
func Hash(token []byte) []byte {
	h := sha256.Sum256(token)
	return h[:]
}

// HashPassword returns a salted Argon2id hash.
func HashPassword(password string) (string, error) {
	if len([]rune(password)) < MinPassword {
		return "", fmt.Errorf("the password needs at least %d characters", MinPassword)
	}
	if len(password) > 1024 {
		return "", errors.New("the password is too long")
	}
	salt := RandomToken(16)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime,
		argonThreads, enc.EncodeToString(salt), enc.EncodeToString(argonKey(password, salt))), nil
}

func argonKey(password string, salt []byte) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
}

// CheckPassword compares a password with a hash from HashPassword. With an
// empty hash it does the same work and fails, so that response times do not
// reveal which users exist.
func CheckPassword(password, hash string) bool {
	if len(password) > 1024 {
		return false
	}
	parts := strings.Split(hash, "$")
	prefix := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, argonMemory, argonTime, argonThreads)
	if len(parts) != 6 || !strings.HasPrefix(hash, prefix) {
		argonKey(password, make([]byte, 16))
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	return subtle.ConstantTimeCompare(argonKey(password, salt), want) == 1
}

const totpStep = 30

func totpCode(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	_ = binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0xf
	n := binary.BigEndian.Uint32(sum[off:]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1_000_000)
}

// TOTPCode returns the one-time code for a moment in time.
func TOTPCode(secret []byte, at time.Time) string { return totpCode(secret, at.Unix()/totpStep) }

// TOTPURL returns the address that an authenticator app reads from a QR code.
func TOTPURL(cluster, account string, secret []byte) string {
	q := url.Values{
		"secret": {base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)},
		"issuer": {"LFMconnect " + cluster},
	}
	// Authenticator apps do not all read "+" as a space.
	return "otpauth://totp/" + url.PathEscape("LFMconnect "+cluster+":"+account) + "?" +
		strings.ReplaceAll(q.Encode(), "+", "%20")
}

// TOTP checks one-time codes and refuses to accept a code twice.
type TOTP struct {
	mu   sync.Mutex
	used map[string]int64
}

// Check reports whether code is valid for the user now. It allows clocks to
// differ by one step.
func (t *TOTP) Check(user string, secret []byte, code string, now time.Time) bool {
	code = strings.ReplaceAll(code, " ", "")
	step := now.Unix() / totpStep
	t.mu.Lock()
	defer t.mu.Unlock()
	for s := step - 1; s <= step+1; s++ {
		if subtle.ConstantTimeCompare([]byte(totpCode(secret, s)), []byte(code)) == 1 {
			if s <= t.used[user] {
				return false
			}
			if t.used == nil {
				t.used = map[string]int64{}
			}
			t.used[user] = s
			return true
		}
	}
	return false
}
