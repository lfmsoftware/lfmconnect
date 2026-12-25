// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

const bossPassword = "correct horse battery"

func startWithPassword(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	s, _ := startServer(t)
	hash, err := auth.HashPassword(bossPassword)
	if err != nil {
		t.Fatal(err)
	}
	s.change(t, store.Change{Reinvite: &store.Invite{User: "boss", TokenHash: []byte("x"), Expires: time.Now().Add(time.Hour)}})
	s.change(t, store.Change{AcceptInvite: &store.Accept{User: "boss", PasswordHash: hash}})
	// The new invitation took the authenticator app away.
	s.change(t, store.Change{SetAuthenticator: &store.Authenticator{User: "boss", Secret: auth.RandomToken(20)}})
	return s, s.webHandler()
}

func signIn(t *testing.T, h http.Handler, ip, name, password, code string) int {
	t.Helper()
	b, err := json.Marshal(map[string]string{"name": name, "password": password, "code": code})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://localhost/api/login", strings.NewReader(string(b)))
	r.RemoteAddr = net.JoinHostPort(ip, "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func (s *Server) codeNow(at time.Time) string {
	return auth.TOTPCode(s.store.State().Users["boss"].TOTPSecret, at)
}

func TestNetworkOf(t *testing.T) {
	for ip, want := range map[string]string{
		"192.0.2.7": "192.0.2.7", "::ffff:192.0.2.7": "192.0.2.7",
		"2001:db8:1:2::9": "2001:db8:1:2::/64", "2001:db8:1:2:ffff::": "2001:db8:1:2::/64", "odd": "odd",
	} {
		if got := networkOf(ip); got != want {
			t.Errorf("networkOf(%s) = %s, want %s", ip, got, want)
		}
	}
}

func TestSignInTriesOfOneNetworkCountTogether(t *testing.T) {
	_, h := startWithPassword(t)
	checked := 0
	for i := range 20 {
		if signIn(t, h, fmt.Sprintf("2001:db8::%x", i+1), fmt.Sprint("user", i), "wrong", "") == http.StatusUnauthorized {
			checked++
		}
	}
	if checked > 6 {
		t.Errorf("%d of 20 tries were checked", checked)
	}
	if got := signIn(t, h, "2001:db8:0:1::1", "nobody", "wrong", ""); got != http.StatusUnauthorized {
		t.Errorf("another network got %d", got)
	}
}

func TestSimultaneousSignInTriesAreCounted(t *testing.T) {
	_, h := startWithPassword(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[int]int{}
	for range 50 {
		wg.Go(func() {
			code := signIn(t, h, "192.0.2.1", "boss", bossPassword, "wrong")
			mu.Lock()
			defer mu.Unlock()
			got[code]++
		})
	}
	wg.Wait()
	if got[http.StatusUnauthorized] > 6 {
		t.Errorf("answers: %v", got)
	}
}

func TestGuessingCodesFromManyNetworks(t *testing.T) {
	s, h := startWithPassword(t)
	now := time.Now()
	const home = "192.0.2.1"
	if got := signIn(t, h, home, "boss", bossPassword, s.codeNow(now.Add(-30*time.Second))); got != http.StatusOK {
		t.Fatalf("the first sign-in got %d", got)
	}
	for i := range 6 {
		signIn(t, h, fmt.Sprintf("198.51.100.%d", i+1), "boss", bossPassword, "wrong")
	}
	// Even the right code does not help from an unknown network now.
	if got := signIn(t, h, "203.0.113.1", "boss", bossPassword, s.codeNow(now)); got != http.StatusUnauthorized {
		t.Errorf("a new network got %d", got)
	}
	if got := signIn(t, h, home, "boss", bossPassword, s.codeNow(now.Add(30*time.Second))); got != http.StatusOK {
		t.Errorf("the real user was locked out where they had signed in before: %d", got)
	}
}

func TestWrongPasswordsNeverLockTheUserElsewhere(t *testing.T) {
	s, h := startWithPassword(t)
	for i := range 10 {
		signIn(t, h, fmt.Sprintf("198.51.100.%d", i+1), "boss", "wrong", "")
	}
	if got := signIn(t, h, "192.0.2.1", "boss", bossPassword, s.codeNow(time.Now())); got != http.StatusOK {
		t.Errorf("the real user got %d", got)
	}
}

func TestAFloodLeavesPlacesForKnownNetworks(t *testing.T) {
	s, h := startWithPassword(t)
	if _, _, err := s.sessions.Create(auth.Session{User: "boss", Device: "Browser", Network: "192.0.2.1"}); err != nil {
		t.Fatal(err)
	}
	for range maxSignIns {
		s.signInPlaces <- struct{}{}
	}
	if got := signIn(t, h, "198.51.100.1", "boss", bossPassword, ""); got != http.StatusServiceUnavailable {
		t.Errorf("an unknown network got %d", got)
	}
	if got := signIn(t, h, "192.0.2.1", "boss", bossPassword, s.codeNow(time.Now())); got != http.StatusOK {
		t.Errorf("a known network got %d", got)
	}
}

func TestFailedSignInSavesAShortName(t *testing.T) {
	s, h := startWithPassword(t)
	signIn(t, h, "192.0.2.1", strings.Repeat("a", 60_000), "wrong", "")
	eventually(t, "the audit entry", func() bool {
		e, err := s.store.RecentAudit(1)
		return err == nil && len(e) == 1 && e[0].Action == "sign-in failed" && len(e[0].Detail) < 300
	})
}

func TestUnfinishedRequestIsClosed(t *testing.T) {
	s, _ := startServer(t)
	for _, addr := range []string{s.cfg.WebAddr, s.cfg.NodeAddr} {
		t.Run(addr, func(t *testing.T) {
			t.Parallel()
			var c *tls.Conn
			eventually(t, "the port", func() (ok bool) {
				var err error
				c, err = tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec,noctx // a local test
				return err == nil
			})
			defer func() { _ = c.Close() }()
			path := "/api/login"
			if addr == s.cfg.NodeAddr {
				path = "/v1/enrol"
			}
			if _, err := fmt.Fprintf(c, "POST %s HTTP/1.1\r\nHost: localhost\r\nContent-Length: 100\r\n\r\n{", path); err != nil {
				t.Fatal(err)
			}
			_ = c.SetReadDeadline(time.Now().Add(bodyTime + 5*time.Second))
			var err error
			for b := make([]byte, 1000); err == nil; _, err = c.Read(b) { //nolint:revive // reads until the end
			}
			if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() {
				t.Error("the connection is still open")
			}
		})
	}
}

func TestConnectionLimits(t *testing.T) {
	l := &connLimiter{known: func(n string) bool { return n == "known" }, open: map[string]int{}}
	for i := range maxNetworkConns {
		if !l.take("a") {
			t.Fatalf("connection %d was refused", i)
		}
	}
	if l.take("a") {
		t.Error("one network got too many connections")
	}
	for i := 0; l.total < maxConns; i++ {
		if !l.take(fmt.Sprint("n", i)) {
			t.Fatal("refused below the limit")
		}
	}
	if l.take("new") {
		t.Error("the port got too many connections")
	}
	if !l.take("known") {
		t.Error("a known network was kept out")
	}
	l.give("known")
	l.give("a")
	if !l.take("new") || l.open["known"] != 0 {
		t.Error("a closed connection did not make room")
	}
}

func TestClosedConnectionsAreCountedOnce(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // a local test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = inner.Close() }()
	l := &connLimiter{Listener: inner, known: func(string) bool { return false }, open: map[string]int{}}
	client, err := net.Dial("tcp", inner.Addr().String()) //nolint:noctx // a local test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	c, err := l.Accept()
	if err != nil || l.total != 1 {
		t.Fatal(err, l.total)
	}
	_ = c.Close()
	_ = c.Close()
	if l.total != 0 || len(l.open) != 0 {
		t.Error("the count is wrong", l.total, l.open)
	}
}
