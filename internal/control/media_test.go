// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"math/rand/v2"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// router stands between a radio node and the control node, as a home router
// with address translation does. Only the node can open a way through it.
type router struct {
	t      *testing.T
	target *net.UDPAddr
	inside *net.UDPConn

	mu      sync.Mutex
	outside map[string]*net.UDPConn // by the node's address
	loss    float64
	blocked bool
	hold    time.Duration // extra delay on the TCP side
	udp     int           // packets let through
}

const routerIP = "127.0.0.2"

// startRouter makes the control node reachable at routerIP too.
func startRouter(t *testing.T, s *Server) *router {
	t.Helper()
	inside, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP(routerIP), Port: s.cfg.MediaPort})
	if err != nil {
		t.Skip("this computer has no second loopback address:", err)
	}
	r := &router{t: t, inside: inside, outside: map[string]*net.UDPConn{}, target: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.cfg.MediaPort}}
	_, port, _ := net.SplitHostPort(s.cfg.NodeAddr)
	tcp, err := net.Listen("tcp", net.JoinHostPort(routerIP, port)) //nolint:noctx // closed below
	if err != nil {
		t.Fatal(err)
	}
	go r.fromInside()
	go func() {
		for {
			a, err := tcp.Accept()
			if err != nil {
				return
			}
			b, err := net.Dial("tcp", s.cfg.NodeAddr) //nolint:noctx // closed when a is
			if err != nil {
				_ = a.Close()
				continue
			}
			go r.pipe(a, b)
			go r.pipe(b, a)
		}
	}()
	t.Cleanup(func() { _ = tcp.Close(); _ = inside.Close(); r.forget() })
	return r
}

func (r *router) pipe(to, from net.Conn) {
	defer func() { _ = to.Close(); _ = from.Close() }()
	buf := make([]byte, 16<<10)
	for {
		n, err := from.Read(buf)
		if err != nil {
			return
		}
		r.mu.Lock()
		hold := r.hold
		r.mu.Unlock()
		time.Sleep(hold)
		if _, err := to.Write(buf[:n]); err != nil {
			return
		}
	}
}

// pass decides about one UDP packet. The caller holds r.mu.
func (r *router) pass() bool {
	if r.blocked || rand.Float64() < r.loss { //nolint:gosec // not a secret
		return false
	}
	r.udp++
	return true
}

func (r *router) fromInside() {
	buf := make([]byte, 2048)
	for {
		n, from, err := r.inside.ReadFromUDP(buf)
		if err != nil {
			return
		}
		r.mu.Lock()
		out := r.outside[from.String()]
		if out == nil {
			if out, err = net.DialUDP("udp", nil, r.target); err != nil {
				r.mu.Unlock()
				continue
			}
			r.outside[from.String()] = out
			go r.fromOutside(out, from)
		}
		if r.pass() {
			_, _ = out.Write(buf[:n])
		}
		r.mu.Unlock()
	}
}

func (r *router) fromOutside(out *net.UDPConn, to *net.UDPAddr) {
	buf := make([]byte, 2048)
	for {
		n, err := out.Read(buf)
		if err != nil {
			return
		}
		r.mu.Lock()
		if r.pass() {
			_, _ = r.inside.WriteToUDP(buf[:n], to)
		}
		r.mu.Unlock()
	}
}

// forget drops all translations, so the next packets come from new ports.
func (r *router) forget() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, c := range r.outside {
		_ = c.Close()
		delete(r.outside, k)
	}
}

func (r *router) set(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f()
}

// startNodeBehind runs a radio node that reaches the control node only through
// the router.
func startNodeBehind(t *testing.T, s *Server, radioID string) *radio.Sim {
	t.Helper()
	direct := s.cfg.NodeHost
	s.cfg.NodeHost = strings.Replace(direct, "127.0.0.1", routerIP, 1)
	defer func() { s.cfg.NodeHost = direct }()
	return startNode(t, s, radioID, time.Minute)
}

func (s *Server) overUDP(radioID string) bool {
	s.mu.Lock()
	l := s.radios[radioID]
	s.mu.Unlock()
	if l == nil {
		return false
	}
	m := l.udp()
	return m != nil && m.path.Up()
}

// checkBothWays has a user and the radio talk for a second each.
func checkBothWays(t *testing.T, s *Server, sim *radio.Sim, u *listener, during func()) {
	t.Helper()
	_, before := sim.Transmitted()
	stop := talk(t, s, "u")
	eventually(t, "the radio is keyed", sim.PTT)
	time.Sleep(500 * time.Millisecond)
	during()
	time.Sleep(time.Second)
	stop()
	s.hub.Release("tg", "u")
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	audio, keyed := sim.Transmitted()
	if keyed-before != 1 {
		t.Errorf("the radio was keyed %d times, want once", keyed-before)
	}
	if got := loudness(audio); len(audio) < 60 || got < 4000 || got > 10000 {
		t.Errorf("transmitted %d frames at level %.0f, want at least 60 at about 6950", len(audio), got)
	}
	time.Sleep(200 * time.Millisecond) // the squelch is ignored for a moment
	heard := u.count()
	sim.Call(true)
	time.Sleep(500 * time.Millisecond)
	during()
	time.Sleep(500 * time.Millisecond)
	sim.Call(false)
	if n := u.count() - heard; n < 35 {
		t.Errorf("the user heard %d packets of about 50", n)
	}
	time.Sleep(400 * time.Millisecond)
}

func TestSpeechGoesOverUDPBehindNAT(t *testing.T) {
	s, _ := startServer(t)
	r := startRouter(t, s)
	sim := startNodeBehind(t, s, "r1")
	u := joinUser(t, s, "u")
	eventually(t, "UDP works", func() bool { return s.overUDP("r1") })
	// TCP is now so slow that it alone could not keep the radio keyed. Many UDP
	// packets are lost, and the router gives the node new ports all the time.
	r.set(func() { r.hold, r.loss = 500*time.Millisecond, 0.1 })
	checkBothWays(t, s, sim, u, r.forget)
	if !s.overUDP("r1") {
		t.Error("UDP no longer works")
	}
}

func TestSpeechFallsBackToTCP(t *testing.T) {
	s, _ := startServer(t)
	r := startRouter(t, s)
	r.set(func() { r.blocked = true })
	sim := startNodeBehind(t, s, "r1")
	u := joinUser(t, s, "u")
	checkBothWays(t, s, sim, u, func() {})
	r.set(func() { r.blocked = false })
	eventually(t, "UDP works later", func() bool { return s.overUDP("r1") })
	checkBothWays(t, s, sim, u, func() {})
	// If UDP stops in the middle of a call, the heartbeats on TCP keep the call
	// going and the speech follows.
	checkBothWays(t, s, sim, u, func() {
		r.set(func() { r.blocked = true })
		time.Sleep(link.PathTimeout)
	})
	if s.overUDP("r1") {
		t.Error("UDP counts as working although it is blocked")
	}
}

func TestSlowTCPDoesNotCutTheLink(t *testing.T) {
	s, _ := startServer(t)
	r := startRouter(t, s)
	sim := startNodeBehind(t, s, "r1")
	joinUser(t, s, "u")
	eventually(t, "UDP works", func() bool { return s.overUDP("r1") })
	defer talk(t, s, "u")()
	eventually(t, "the radio is keyed", sim.PTT)
	r.set(func() { r.hold = link.DeadAfter + time.Second })
	time.Sleep(link.DeadAfter + time.Second/2)
	if _, keyed := sim.Transmitted(); !sim.PTT() || keyed != 1 {
		t.Errorf("PTT is %v after keying %d times, want one transmission", sim.PTT(), keyed)
	}
}

func TestLostLinkReleasesPTTOverUDP(t *testing.T) {
	s, _ := startServer(t)
	r := startRouter(t, s)
	sim := startNodeBehind(t, s, "r1")
	joinUser(t, s, "u")
	eventually(t, "UDP works", func() bool { return s.overUDP("r1") })
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the radio is keyed", sim.PTT)
	r.set(func() { r.hold, r.blocked = time.Hour, true })
	cut := time.Now()
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	if d := time.Since(cut); d > link.MaxAge+200*time.Millisecond {
		t.Errorf("released after %v", d)
	}
}
