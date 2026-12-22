// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

const identityFile = "node.json"

// ErrNotEnrolled means that this node has not joined a cluster yet.
var ErrNotEnrolled = errors.New("this radio node is not enrolled yet")

// Identity is what the node needs to connect. It holds the private key, which
// is created here and never leaves the node.
type Identity struct {
	Address     string `json:"address"`
	NodeID      string `json:"radioId"`
	Key         string `json:"key"`
	Certificate []byte `json:"certificate"`
	CA          []byte `json:"ca"`
}

// LoadIdentity reads the identity saved by Enrol.
func LoadIdentity(dir string) (*Identity, error) {
	b, err := os.ReadFile(filepath.Join(dir, identityFile)) //nolint:gosec // the administrator chooses dir
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotEnrolled
	}
	if err != nil {
		return nil, err
	}
	id := new(Identity)
	if err := json.Unmarshal(b, id); err != nil {
		return nil, fmt.Errorf("%s is damaged: %w", identityFile, err)
	}
	return id, nil
}

func (id *Identity) save(dir string) error {
	b, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, identityFile), b)
}

// writeFile replaces a file so that a power cut leaves the old or the new one.
func writeFile(path string, b []byte) error {
	tmp := path + ".new"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) //nolint:gosec // the administrator chooses the folder
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (id *Identity) tlsConfig() (*tls.Config, error) {
	key, err := link.ParseKey([]byte(id.Key))
	if err != nil {
		return nil, fmt.Errorf("reading the node's key: %w", err)
	}
	ca, err := x509.ParseCertificate(id.CA)
	if err != nil {
		return nil, fmt.Errorf("reading the cluster's certificate: %w", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		ServerName:   link.ServerName,
		RootCAs:      pool,
		Certificates: []tls.Certificate{{Certificate: [][]byte{id.Certificate}, PrivateKey: key}},
	}, nil
}

// Enrol joins the cluster with an enrolment code and saves the new identity.
func Enrol(ctx context.Context, dir, code string) (*Identity, error) {
	e, err := link.ParseEnrolment(code)
	if err != nil {
		return nil, err
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(link.EnrolRequest{NodeID: e.NodeID, Token: e.Token, CSR: csr})
	if err != nil {
		return nil, err
	}

	var ca *x509.Certificate
	client := &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			ServerName: link.ServerName,
			// The node does not have the cluster's CA yet, so the usual check
			// cannot work. VerifyConnection replaces it with a stricter one:
			// the CA must be the one named in the enrolment code.
			InsecureSkipVerify: true, //nolint:gosec // see VerifyConnection
			VerifyConnection: func(cs tls.ConnectionState) error {
				ca, err = verifyPinned(cs, e.CAHash)
				return err
			},
		}},
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+e.Address+link.EnrolPath, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach the control node: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the control node refused: %s", bytes.TrimSpace(b))
	}
	var reply link.EnrolResponse
	if err := json.Unmarshal(b, &reply); err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(reply.Certificate)
	if err != nil {
		return nil, err
	}
	if pub, ok := cert.PublicKey.(ed25519.PublicKey); !ok || !pub.Equal(key.Public()) {
		return nil, errors.New("the control node returned a certificate for another key")
	}
	pemKey, err := link.EncodeKey(key)
	if err != nil {
		return nil, err
	}
	id := &Identity{Address: e.Address, NodeID: e.NodeID, Key: string(pemKey), Certificate: reply.Certificate, CA: ca.Raw}
	return id, id.save(dir)
}

func verifyPinned(cs tls.ConnectionState, caHash []byte) (*x509.Certificate, error) {
	for _, c := range cs.PeerCertificates {
		h := sha256.Sum256(c.Raw)
		if subtle.ConstantTimeCompare(h[:], caHash) != 1 {
			continue
		}
		pool := x509.NewCertPool()
		pool.AddCert(c)
		_, err := cs.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: pool, DNSName: link.ServerName})
		return c, err
	}
	return nil, errors.New("this is not the control node that the enrolment code was made for")
}

// Expires returns when the node's certificate expires.
func (id *Identity) Expires() (time.Time, error) {
	c, err := x509.ParseCertificate(id.Certificate)
	if err != nil {
		return time.Time{}, err
	}
	return c.NotAfter, nil
}
