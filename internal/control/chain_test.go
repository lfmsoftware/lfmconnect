// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pion/opus"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/node"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

var lastPort atomic.Int32

// freePort returns a port that nothing uses. It stays below the ports that the
// system gives to outgoing connections (from 32768 on Linux), because a
// connection of another test could take one of those before the server does.
func freePort(t *testing.T, network string) int {
	t.Helper()
	const first, count = 20000, 10000
	lastPort.CompareAndSwap(0, rand.Int32N(count)+1) //nolint:gosec // not a secret
	for range count {
		port := first + int(lastPort.Add(1))%count
		var c io.Closer
		var err error
		if network == "udp" {
			c, err = net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: port})
		} else {
			c, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)) //nolint:noctx // closed at once
		}
		if err == nil {
			_ = c.Close()
			return port
		}
	}
	t.Fatal("found no free port")
	return 0
}

// recoveryKey is the master recovery key of every test cluster.
var recoveryKey = ed25519.NewKeyFromSeed(make([]byte, 32))

// startServer runs a control node with a founded cluster and one talkgroup.
func startServer(t *testing.T) (*Server, context.CancelFunc) {
	t.Helper()
	s := newServer(t, "test", t.TempDir())
	s.found(t)
	return s, s.start(t)
}

func newServer(t *testing.T, name, dir string) *Server {
	t.Helper()
	nodeAddr := fmt.Sprintf("127.0.0.1:%d", freePort(t, "tcp"))
	s, err := New(Config{
		Dir: dir, Name: name, SetupAddr: fmt.Sprintf("127.0.0.1:%d", freePort(t, "tcp")),
		WebAddr:  fmt.Sprintf("127.0.0.1:%d", freePort(t, "tcp")),
		NodeAddr: nodeAddr, NodeHost: nodeAddr, MediaPort: freePort(t, "udp"),
	}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (s *Server) found(t *testing.T) {
	t.Helper()
	boss := store.User{
		ID: "boss", Name: "Boss", Email: "boss@example.com", Phone: "1", Handle: "boss", RHA68Handle: "R1",
		TOTPSecret: auth.RandomToken(20), Networks: []string{store.NetworkRHA68},
	}
	key := recoveryKey.Public().(ed25519.PublicKey)
	for _, c := range []store.Change{
		{Founded: &store.Founded{Cluster: store.Cluster{Name: "Test", RecoveryKey: key}, Manager: boss}},
		{AddTalkgroup: &store.Talkgroup{ID: "tg", Name: "TG", Network: store.NetworkRHA68}},
	} {
		if err := s.store.Commit("test", c, nil); err != nil {
			t.Fatal(err)
		}
	}
	close(s.founded)
	s.syncHub()
}

func (s *Server) start(t *testing.T) (stop context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("control node: %v", err)
		}
	})
	t.Cleanup(stop)
	return stop
}

func (s *Server) testCode(t *testing.T, radioID string) string {
	t.Helper()
	token, expires := auth.RandomToken(32), time.Now().Add(time.Hour)
	err := s.store.Commit("test", store.Change{OfferEnrolment: &store.Offer{Node: radioID, TokenHash: auth.Hash(token), Expires: expires}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return link.Enrolment{
		Address: s.cfg.NodeHost, CAHash: s.id.caHash(), NodeID: radioID, Token: token, Expires: expires.Unix(),
	}.String()
}

// testHardware is a node's interface cards, made of software. The card named
// "a" belongs to profile rim-lite, as a real one would.
type testHardware struct {
	mu   sync.Mutex
	sims map[string]*radio.Sim
	// released lists the cards that were released without being in use.
	released []string
}

func (h *testHardware) sim(card string) *radio.Sim {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sims[card]
}

func (h *testHardware) Cards() []radio.Card {
	return []radio.Card{{ID: "a", Name: "Card A"}, {ID: "b", Name: "Card B", ByPort: true}}
}

func (h *testHardware) Open(_ radio.Profile, s radio.Settings, _ *slog.Logger) (radio.Port, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sims[s.Card] = radio.NewSim(radio.SimOptions{})
	return h.sims[s.Card], nil
}

func (h *testHardware) Release(_ radio.Profile, card string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.released = append(h.released, card)
	return nil
}

func onCard(card string) *radio.Settings {
	return &radio.Settings{Card: card, Profile: "rim-lite", RXLevel: 50, TXLevel: 20}
}

func (s *Server) change(t *testing.T, c store.Change) {
	t.Helper()
	if err := s.store.Commit("test", c, nil); err != nil {
		t.Fatal(err)
	}
}

// startComputer enrols and runs a node that has no radios yet.
func startComputer(t *testing.T, s *Server, nodeID string, maxTX time.Duration) *testHardware {
	t.Helper()
	s.change(t, store.Change{AddNode: &store.Node{ID: nodeID, Name: nodeID}})
	hw := &testHardware{sims: map[string]*radio.Sim{}}
	var (
		id   *node.Identity
		err  error
		dir  = t.TempDir()
		code = s.testCode(t, nodeID)
	)
	eventually(t, "the node enrols", func() bool {
		id, err = node.Enrol(t.Context(), dir, code)
		return err == nil
	})
	m, err := node.NewManager(id, dir, hw, maxTX, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); _ = m.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return hw
}

// startNode runs a node with one radio.
func startNode(t *testing.T, s *Server, radioID string, maxTX time.Duration) *radio.Sim {
	t.Helper()
	hw := startComputer(t, s, radioID, maxTX)
	s.change(t, store.Change{AddRadio: &store.Radio{
		ID: radioID, Name: radioID, Network: store.NetworkRHA68, Talkgroup: "tg", Node: radioID, Interface: onCard("a"),
	}})
	s.waitRadio(t, radioID)
	return hw.sim("a")
}

func (s *Server) waitRadio(t *testing.T, radioID string) {
	t.Helper()
	eventually(t, "the radio reports its status", func() bool {
		_, status, ok := s.radioStatus(radioID)
		return ok && status.DeviceOK
	})
}

func (s *Server) radioStatus(id string) (link.Hello, link.Status, bool) {
	s.mu.Lock()
	l := s.radios[id]
	s.mu.Unlock()
	if l == nil {
		return link.Hello{}, link.Status{}, false
	}
	h, st := l.snapshot()
	return h, st, true
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("did not happen: %s", what)
}

// listener is a user member that keeps what it hears.
type listener struct {
	mu      sync.Mutex
	floor   core.Floor
	packets [][]byte
}

func (l *listener) FloorChanged(_ string, f core.Floor) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.floor = f
}

func (l *listener) RadioMuted(string, string, bool) {}

func (l *listener) Audio(_ string, _ uint64, b []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.packets = append(l.packets, b)
}

func (l *listener) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.packets)
}

func joinUser(t *testing.T, s *Server, id string) *listener {
	t.Helper()
	l := &listener{}
	err := s.hub.Join("tg", core.Member{
		ID: id, Name: id, Kind: core.KindUser, Networks: []string{store.NetworkRHA68}, CanTalk: true, Sink: l,
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// talk sends a test tone as a user until stop is called.
func talk(t *testing.T, s *Server, member string) (stop func()) {
	t.Helper()
	spurt, err := s.hub.Talk("tg", member, 0)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := opus.NewEncoder()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(radio.FrameDuration)
		defer tick.Stop()
		pcm, out := make([]float32, radio.FrameSamples), make([]byte, 1500)
		for n := 0; ; {
			for i := range pcm {
				pcm[i] = float32(0.3 * math.Sin(2*math.Pi*1000*float64(n)/radio.SampleRate))
				n++
			}
			size, err := enc.EncodeFloat32(pcm, out)
			if err != nil {
				t.Error(err)
				return
			}
			s.hub.Beat("tg", member, spurt)
			s.hub.Audio("tg", member, append([]byte(nil), out[:size]...))
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}

func loudness(frames []radio.Frame) float64 {
	sum, n := 0.0, 0
	for _, f := range frames {
		for _, v := range f {
			sum += float64(v) * float64(v)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(n))
}

func TestUserTalksThroughRadio(t *testing.T) {
	s, _ := startServer(t)
	sim := startNode(t, s, "r1", time.Minute)
	joinUser(t, s, "u")
	stop := talk(t, s, "u")
	eventually(t, "the radio is keyed", sim.PTT)
	time.Sleep(500 * time.Millisecond)
	stop()
	s.hub.Release("tg", "u")
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	audio, keyed := sim.Transmitted()
	// A sine wave at 0.3 of full scale has an RMS value of about 6950.
	if got := loudness(audio); len(audio) < 20 || got < 4000 || got > 10000 {
		t.Errorf("transmitted %d frames at level %.0f, want at least 20 at about 6950", len(audio), got)
	}
	if keyed != 1 {
		t.Errorf("the radio was keyed %d times, want once", keyed)
	}
}

func TestRadioIsHeardByUsersAndOtherRadios(t *testing.T) {
	s, _ := startServer(t)
	a, b := startNode(t, s, "r1", time.Minute), startNode(t, s, "r2", time.Minute)
	u := joinUser(t, s, "u")
	a.Call(true)
	eventually(t, "the user hears the call", func() bool { return u.count() > 20 })
	eventually(t, "the other radio repeats the call", b.PTT)
	if a.PTT() {
		t.Error("the radio transmitted its own call")
	}
	a.Call(false)
	eventually(t, "the other radio stops", func() bool { return !b.PTT() })
}

func TestTimeoutTimerEndsTheTurn(t *testing.T) {
	s, _ := startServer(t)
	sim := startNode(t, s, "r1", 400*time.Millisecond)
	u := joinUser(t, s, "u")
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the radio is keyed", sim.PTT)
	eventually(t, "the turn is cut", func() bool {
		u.mu.Lock()
		defer u.mu.Unlock()
		return u.floor.Spurt == 0 && !sim.PTT()
	})
	time.Sleep(500 * time.Millisecond)
	if _, keyed := sim.Transmitted(); keyed != 1 {
		t.Errorf("the radio was keyed %d times, want once", keyed)
	}
}

func TestStoppedControlNodeReleasesPTT(t *testing.T) {
	s, stopServer := startServer(t)
	sim := startNode(t, s, "r1", time.Minute)
	joinUser(t, s, "u")
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the radio is keyed", sim.PTT)
	stopServer()
	deadline := time.Now().Add(time.Second)
	for sim.PTT() {
		if time.Now().After(deadline) {
			t.Fatal("the radio still transmits a second after the control node stopped")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestEnrolmentCodeWorksOnceAndReplacingRevokes(t *testing.T) {
	s, _ := startServer(t)
	startNode(t, s, "r1", time.Minute)

	code := s.testCode(t, "r1") // as when a node is replaced
	eventually(t, "the old node is disconnected", func() bool { _, _, ok := s.radioStatus("r1"); return !ok })
	if _, err := node.Enrol(t.Context(), t.TempDir(), code); err != nil {
		t.Fatal(err)
	}
	if _, err := node.Enrol(t.Context(), t.TempDir(), code); err == nil {
		t.Error("the code worked twice")
	}
	time.Sleep(1700 * time.Millisecond) // the old node has tried again by now
	if _, _, ok := s.radioStatus("r1"); ok {
		t.Error("the replaced node connected again")
	}
}

func TestEnrolmentRefusesAnImpostor(t *testing.T) {
	s, _ := startServer(t)
	other, _ := startServer(t)
	if err := s.store.Commit("test", store.Change{AddRadio: &store.Radio{ID: "r1", Name: "R", Network: store.NetworkRHA68, Talkgroup: "tg"}}, nil); err != nil {
		t.Fatal(err)
	}
	e, err := link.ParseEnrolment(s.testCode(t, "r1"))
	if err != nil {
		t.Fatal(err)
	}
	e.Address = other.cfg.NodeHost
	eventually(t, "the other control node answers", func() bool {
		_, err = node.Enrol(t.Context(), t.TempDir(), e.String())
		return err != nil && !strings.Contains(err.Error(), "refused")
	})
	if !strings.Contains(err.Error(), "not the control node") {
		t.Errorf("err = %v", err)
	}
}

func TestManagementNeedsSignInAndRights(t *testing.T) {
	s, _ := startServer(t)
	plain := store.User{ID: "plain", Name: "P", Email: "p@example.com", Phone: "1", Handle: "plain", Networks: nil}
	if err := s.store.Commit("test", store.Change{AddUser: &plain}, nil); err != nil {
		t.Fatal(err)
	}
	h := s.webHandler()
	call := func(cookie, origin string) int {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com/api/admin/talkgroups",
			strings.NewReader(`{"name":"X","network":"RHA68"}`))
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie}) //nolint:gosec // a request cookie has no attributes
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		_, _ = io.Copy(io.Discard, w.Body)
		return w.Code
	}
	if c := call("", ""); c != http.StatusUnauthorized {
		t.Errorf("without signing in: %d", c)
	}
	// The boss in these tests has no management rights either.
	if c := call(testSession(t, s, "plain"), ""); c != http.StatusForbidden {
		t.Errorf("without the right: %d", c)
	}
	if c := call(testSession(t, s, "boss"), "https://evil.example"); c != http.StatusForbidden {
		t.Errorf("from another site: %d", c)
	}
}

func TestClientIPBelievesOnlyTrustedProxies(t *testing.T) {
	s := &Server{cfg: Config{TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}}
	for _, c := range []struct{ remote, forwarded, want string }{
		{"192.0.2.1:5", "198.51.100.7", "192.0.2.1"},
		{"10.0.0.1:5", "198.51.100.7", "198.51.100.7"},
		{"10.0.0.1:5", "203.0.113.9, 198.51.100.7", "198.51.100.7"},
		{"10.0.0.1:5", "", "10.0.0.1"},
	} {
		r := &http.Request{RemoteAddr: c.remote, Header: http.Header{"X-Forwarded-For": {c.forwarded}}}
		if got := s.clientIP(r); got != c.want {
			t.Errorf("clientIP(%s, %q) = %s, want %s", c.remote, c.forwarded, got, c.want)
		}
	}
}
