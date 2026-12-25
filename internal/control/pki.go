// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

const (
	keyFile = "control.key"
	caFile  = "ca.pem"

	caLife     = 20 * 365 * 24 * time.Hour
	serverLife = 90 * 24 * time.Hour
	nodeLife   = 2 * 365 * 24 * time.Hour
)

// identity is the control node's own key and the certificate authority that
// signs radio node certificates. Both use one key. Every control node has its own.
type identity struct {
	key ed25519.PrivateKey
	ca  *x509.Certificate
}

// loadIdentity reads the key and CA certificate, or creates them on first start.
func loadIdentity(dir string) (*identity, error) {
	keyPath, caPath := filepath.Join(dir, keyFile), filepath.Join(dir, caFile)
	keyPEM, err := os.ReadFile(keyPath) //nolint:gosec // the administrator chooses dir
	if errors.Is(err, os.ErrNotExist) {
		if err := createIdentity(dir, keyPath, caPath); err != nil {
			return nil, fmt.Errorf("creating the control node's key: %w", err)
		}
		keyPEM, err = os.ReadFile(keyPath) //nolint:gosec // the administrator chooses dir
	}
	if err != nil {
		return nil, err
	}
	key, err := link.ParseKey(keyPEM)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", keyFile, err)
	}
	caPEM, err := os.ReadFile(caPath) //nolint:gosec // the administrator chooses dir
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(caPEM)
	if block == nil {
		return nil, fmt.Errorf("%s is damaged", caFile)
	}
	ca, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", caFile, err)
	}
	return &identity{key: key, ca: ca}, nil
}

func createIdentity(dir, keyPath, caPath string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          link.Serial(),
		Subject:               pkix.Name{CommonName: "LFMconnect cluster CA"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(caLife),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		return err
	}
	keyPEM, err := link.EncodeKey(key)
	if err != nil {
		return err
	}
	// The key is written last, because its presence means that both exist.
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(caPath, caPEM, 0o600); err != nil {
		return err
	}
	return os.WriteFile(keyPath, keyPEM, 0o600)
}

func (id *identity) caHash() []byte {
	h := sha256.Sum256(id.ca.Raw)
	return h[:]
}

// testCert makes a self-signed web certificate for local tests. It uses ECDSA,
// because browsers do not support Ed25519 certificates.
func testCert(name string) (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: link.Serial(),
		Subject:      pkix.Name{CommonName: name},
		DNSNames:     []string{name},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(serverLife),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// serverCert makes a short-lived certificate for the radio node port.
func (id *identity) serverCert(names ...string) (*tls.Certificate, error) {
	return id.leaf(names[0], x509.ExtKeyUsageServerAuth, names...)
}

// leaf makes a certificate and its key, for this control node itself.
func (id *identity) leaf(commonName string, usage x509.ExtKeyUsage, names ...string) (*tls.Certificate, error) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: link.Serial(),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(serverLife),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	for _, n := range names {
		if ip := net.ParseIP(n); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, n)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, id.ca, pub, id.key)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{der, id.ca.Raw}, PrivateKey: key}, nil
}

// nodeCert signs a radio node's certificate request.
func (id *identity) nodeCert(nodeID string, csrDER []byte) (*x509.Certificate, error) {
	csr, err := x509.ParseCertificateRequest(csrDER)
	if err != nil {
		return nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, err
	}
	if _, ok := csr.PublicKey.(ed25519.PublicKey); !ok {
		return nil, errors.New("radio nodes must use an Ed25519 key")
	}
	now := time.Now()
	// Only the public key is taken from the request.
	tmpl := &x509.Certificate{
		SerialNumber: link.Serial(),
		Subject:      pkix.Name{CommonName: nodeID},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(nodeLife),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, id.ca, csr.PublicKey, id.key)
	if err != nil {
		return nil, err
	}
	return x509.ParseCertificate(der)
}

// serverCerts renews the certificate for the given names before it expires.
type serverCerts struct {
	id    *identity
	names []string
	cache chan *tls.Certificate // holds one entry and doubles as the lock
	made  time.Time
}

func newServerCerts(id *identity, names ...string) *serverCerts {
	s := &serverCerts{id: id, names: names, cache: make(chan *tls.Certificate, 1)}
	s.cache <- nil
	return s
}

func (s *serverCerts) get(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	c := <-s.cache
	var err error
	if c == nil || time.Since(s.made) > serverLife/2 {
		var fresh *tls.Certificate
		if fresh, err = s.id.serverCert(s.names...); err == nil {
			c, s.made = fresh, time.Now()
		}
	}
	s.cache <- c
	if c != nil {
		err = nil
	}
	return c, err
}
