// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

// These tests run the firmware of the ESP32-S3 radio node as a program, against
// control nodes that are false or have the wrong time. See esp32_test.go.

// falseControl can enrol a node, and then show it any certificate and date.
type falseControl struct {
	id   *identity
	addr string

	mu     sync.Mutex
	paths  []string // what was asked for
	date   time.Time
	cert   *tls.Certificate
	newest uint16 // version of TLS
}

func newFalseControl(t *testing.T) *falseControl {
	t.Helper()
	id, err := loadIdentity(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	good, err := id.serverCert(link.ServerName)
	if err != nil {
		t.Fatal(err)
	}
	f := &falseControl{id: id, cert: good, newest: tls.VersionTLS13}
	s := httptest.NewUnstartedServer(http.HandlerFunc(f.serve))
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{*good},
		GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: f.newest, Certificates: []tls.Certificate{*f.cert}, ClientAuth: tls.RequestClientCert}, nil
		},
	}
	s.StartTLS()
	t.Cleanup(s.Close)
	f.addr = s.Listener.Addr().String()
	return f
}

func (f *falseControl) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.Path)
	if !f.date.IsZero() {
		w.Header().Set("Date", f.date.UTC().Format(http.TimeFormat))
	}
	f.mu.Unlock()
	switch r.URL.Path {
	case link.EnrolPath:
		var q link.EnrolRequest
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			return
		}
		c, err := f.id.nodeCert(q.NodeID, q.CSR)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string][]byte{"certificate": c.Raw})
	case "/v1/setup":
		// Enough of a WebSocket for the board to take the sign-in as good.
		w.Header().Set("Connection", "Upgrade")
		w.Header().Set("Upgrade", "websocket")
		w.WriteHeader(http.StatusSwitchingProtocols)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// asked tells whether the board has asked for the time, and whether it has
// signed in, since the last change.
func (f *falseControl) asked() (clock, signedIn bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.paths, "/"), slices.ContainsFunc(f.paths, func(p string) bool { return p != "/" })
}

func (f *falseControl) change(do func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	do()
	f.paths = nil
}

// enrol makes a board that belongs to this control node, stops it and returns
// what it has stored.
func (f *falseControl) enrol(t *testing.T) string {
	t.Helper()
	stored := t.TempDir()
	b := startESP32Program(t, stored)
	b.enterCode(f)
	within(t, 30*time.Second, "the board enrols", b.next("Enrolled."))
	b.stop()
	f.change(func() {})
	return stored
}

func (b *esp32) enterCode(f *falseControl) {
	b.t.Helper()
	within(b.t, 30*time.Second, "the board starts", func() bool { return strings.Contains(b.said(), "not enrolled yet") })
	e := link.Enrolment{Address: f.addr, CAHash: f.id.caHash(), NodeID: "esp", Token: []byte("0123456789abcdef"), Expires: time.Now().Add(time.Hour).Unix()}
	b.enter("enrol " + e.String())
}

// certKind tells how a certificate differs from the right one.
type certKind struct {
	name     string // instead of the control node's
	usage    x509.ExtKeyUsage
	otherCA  bool // signed by another cluster, whose CA it shows
	byServer bool // signed with the control node's certificate, which is no CA
	broken   bool // the signature does not fit
	copied   bool // the certificate is right, but its key is unknown
	expired  bool
}

func (f *falseControl) make(t *testing.T, k certKind) *tls.Certificate {
	t.Helper()
	fail := func(err error) {
		if err != nil {
			t.Helper()
			t.Fatal(err)
		}
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	fail(err)
	now := time.Now()
	c := &x509.Certificate{
		SerialNumber: link.Serial(),
		Subject:      pkix.Name{CommonName: link.ServerName},
		DNSNames:     []string{link.ServerName},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if k.name != "" {
		c.Subject.CommonName, c.DNSNames = k.name, []string{k.name}
	}
	if k.usage != 0 {
		c.ExtKeyUsage = []x509.ExtKeyUsage{k.usage}
	}
	if k.expired {
		c.NotBefore, c.NotAfter = now.Add(-48*time.Hour), now.Add(-24*time.Hour)
	}
	signer, signerKey, chain := f.id.ca, f.id.key, [][]byte{f.id.ca.Raw}
	if k.otherCA {
		other, err := loadIdentity(t.TempDir())
		fail(err)
		signer, signerKey, chain = other.ca, other.key, [][]byte{other.ca.Raw, f.id.ca.Raw}
	}
	if k.byServer {
		server, err := f.id.serverCert(link.ServerName)
		fail(err)
		signer, err = x509.ParseCertificate(server.Certificate[0])
		fail(err)
		signerKey = server.PrivateKey.(ed25519.PrivateKey)
		chain = [][]byte{signer.Raw, f.id.ca.Raw}
	}
	der, err := x509.CreateCertificate(rand.Reader, c, signer, pub, signerKey)
	fail(err)
	if k.broken {
		der[len(der)-5] ^= 1
	}
	if k.copied {
		_, key, err = ed25519.GenerateKey(rand.Reader)
		fail(err)
	}
	return &tls.Certificate{Certificate: append([][]byte{der}, chain...), PrivateKey: key}
}

func TestESP32RefusesFalseControlNodes(t *testing.T) {
	// An expired certificate may still give the time, because the board can't
	// know that it has expired before it has the time.
	check := func(t *testing.T, f *falseControl, stored string, clock, signIn bool) {
		t.Helper()
		b := startESP32Program(t, stored)
		if clock || signIn {
			within(t, 30*time.Second, "it does what it may", func() bool {
				c, s := f.asked()
				return c == clock && s == signIn
			})
		} else {
			within(t, 30*time.Second, "it notices", b.next("not connected to the control node"))
		}
		time.Sleep(4 * time.Second) // it tries again
		if c, s := f.asked(); c != clock || s != signIn {
			t.Errorf("asked for the time: %v, signed in: %v, want %v and %v", c, s, clock, signIn)
		}
	}
	for name, k := range map[string]certKind{
		"right certificate":               {},
		"another cluster":                 {otherCA: true},
		"another name":                    {name: "other.example.com"},
		"a radio node's certificate":      {usage: x509.ExtKeyUsageClientAuth},
		"broken signature":                {broken: true},
		"copied certificate":              {copied: true},
		"signed by the server's own cert": {byServer: true},
	} {
		for _, expired := range []bool{false, true} {
			k := k
			k.expired = expired
			t.Run(name+map[bool]string{true: ", expired"}[expired], func(t *testing.T) {
				t.Parallel()
				f := newFalseControl(t)
				stored := f.enrol(t)
				cert := f.make(t, k)
				f.change(func() { f.cert = cert })
				right := k == certKind{expired: expired}
				check(t, f, stored, right, right && !expired)
			})
		}
	}
	t.Run("TLS 1.2", func(t *testing.T) {
		t.Parallel()
		f := newFalseControl(t)
		stored := f.enrol(t)
		f.change(func() { f.newest = tls.VersionTLS12 })
		check(t, f, stored, false, false)
	})
	t.Run("at enrolment", func(t *testing.T) {
		t.Parallel()
		f := newFalseControl(t)
		cert := f.make(t, certKind{otherCA: true})
		f.change(func() { f.cert = cert })
		b := startESP32Program(t, t.TempDir())
		refused := b.next("Not enrolled")
		b.enterCode(f)
		within(t, 30*time.Second, "it refuses", refused)
		if clock, more := f.asked(); clock || more {
			t.Error("the board sent something to a false control node")
		}
	})
}

// A control node with a wrong clock must not lock the board out after its clock
// has been put right.
func TestESP32GetsOverAWrongTime(t *testing.T) {
	t.Parallel()
	f := newFalseControl(t)
	stored := f.enrol(t)
	f.change(func() { f.date = time.Now().AddDate(5, 0, 0) })
	b := startESP32Program(t, stored)
	within(t, 30*time.Second, "it takes the wrong time", func() bool { clock, _ := f.asked(); return clock })
	time.Sleep(3 * time.Second)
	if _, signedIn := f.asked(); signedIn {
		t.Fatal("it accepted a certificate that had expired at that time")
	}
	f.change(func() { f.date = time.Time{} })
	signedIn := func() bool { _, s := f.asked(); return s }
	within(t, 60*time.Second, "it signs in by itself", signedIn)
	b.stop()
	f.change(func() {})
	startESP32Program(t, stored)
	within(t, 30*time.Second, "it signs in after a new start", signedIn)
}
