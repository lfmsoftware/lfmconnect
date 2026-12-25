// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
)

// ServerName is the name in every control node's certificate on the radio node
// port. It is fixed, so that a control node can change address freely.
const ServerName = "control.lfmconnect.internal"

// KeyHash returns the SHA-256 of a certificate's public key.
func KeyHash(c *x509.Certificate) []byte {
	h := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	return h[:]
}

// Serial returns a random certificate serial number.
func Serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127)) // crypto/rand never fails
	return n
}

// EncodeKey returns a private key as PEM.
func EncodeKey(k ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// ParseKey reads a key written by EncodeKey.
func ParseKey(b []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("no key found")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	ed, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("not an Ed25519 key")
	}
	return ed, nil
}

// ErrPinned means that the other side is not the one that made the code.
var ErrPinned = errors.New("this is not the control node that the code was made for")

// PinnedTLS returns settings for connecting to a control node whose CA is known
// only by its hash, from a code that the control node made. found gets the CA,
// and may be nil.
func PinnedTLS(caHash []byte, found func(*x509.Certificate)) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		ServerName: ServerName,
		// The usual check cannot work without the CA. VerifyConnection replaces
		// it with a stricter one: the CA must be the one named in the code.
		InsecureSkipVerify: true, //nolint:gosec // see VerifyConnection
		VerifyConnection: func(cs tls.ConnectionState) error {
			for _, c := range cs.PeerCertificates {
				h := sha256.Sum256(c.Raw)
				if subtle.ConstantTimeCompare(h[:], caHash) != 1 {
					continue
				}
				pool := x509.NewCertPool()
				pool.AddCert(c)
				if _, err := cs.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: pool, DNSName: ServerName}); err != nil {
					return err
				}
				if found != nil {
					found(c)
				}
				return nil
			}
			return ErrPinned
		},
	}
}
