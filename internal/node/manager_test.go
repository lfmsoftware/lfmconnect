// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"log/slog"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// cards counts how often each card is opened, and what is released.
type cards struct {
	mu               sync.Mutex
	opened, released []string
}

func (*cards) Cards() []radio.Card { return nil }

func (c *cards) Open(_ radio.Profile, s radio.Settings, _ *slog.Logger) (radio.Port, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.opened = append(c.opened, s.Card)
	return radio.NewSim(radio.SimOptions{}), nil
}

func (c *cards) Release(_ radio.Profile, card string) error {
	c.released = append(c.released, card)
	return nil
}

func setup(id, card, profile string) link.RadioSetup {
	return link.RadioSetup{ID: id, Settings: radio.Settings{Card: card, Profile: profile}}
}

func newTestManager(t *testing.T, dir string, hw Hardware) *Manager {
	t.Helper()
	m, err := NewManager(testIdentity(t), dir, hw, time.Minute, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.stopAll)
	return m
}

func TestBadSetupsNeverOpenACard(t *testing.T) {
	hw := &cards{}
	m := newTestManager(t, t.TempDir(), hw)
	m.apply([]link.RadioSetup{
		setup("1", "a", "rim-lite"), setup("2", "a", "rim-lite"), // the same card twice
		setup("3", "b", "from-the-future"), setup("4", "", "rim-lite"), setup("5", radio.CardSimulated, "rim-lite"),
	})
	st := m.State()
	if len(st.Radios) != 5 {
		t.Fatalf("%d radios are reported", len(st.Radios))
	}
	for _, r := range st.Radios {
		if r.Problem == "" || r.DeviceOK {
			t.Errorf("radio %s runs: %+v", r.ID, r)
		}
	}
	m.stopAll()
	if len(hw.opened) != 0 {
		t.Errorf("opened %v", hw.opened)
	}
}

func TestARadiosLimitOnlyShortensItsTimer(t *testing.T) {
	m := newTestManager(t, t.TempDir(), &cards{}) // with a timer of one minute
	for limit, want := range map[int]time.Duration{0: time.Minute, 30: 30*time.Second + limitMargin, 180: time.Minute, -5: time.Minute} {
		if got := m.timer(link.RadioSetup{TalkLimit: limit}); got != want {
			t.Errorf("a limit of %d s gives a timer of %v, not %v", limit, got, want)
		}
	}
}

// After a crash, a new process must release what the old one used.
func TestCardsInUseAreReleasedAfterACrash(t *testing.T) {
	dir, hw := t.TempDir(), &cards{}
	m := newTestManager(t, dir, hw)
	m.apply([]link.RadioSetup{setup("1", "a", "rim-lite"), setup("2", "b", "cm119-allstar")})
	if err := ReleaseAll(dir, hw); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(hw.released, []string{"a", "b"}) {
		t.Errorf("released %v", hw.released)
	}
	hw.released = nil
	newTestManager(t, dir, hw)
	if !slices.Equal(hw.released, []string{"a", "b"}) {
		t.Errorf("a new start released %v", hw.released)
	}
}

func TestARadioKeepsItsChannel(t *testing.T) {
	dir, hw := t.TempDir(), SimHardware{}
	channel := func(m *Manager) int {
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			r := m.each(false)[0]
			r.mu.Lock()
			port := r.port
			r.mu.Unlock()
			if port != nil {
				return port.Channel()
			}
		}
		t.Fatal("the radio did not start")
		return 0
	}
	one := setup("1", radio.CardSimulated, radio.ProfileSimulated)
	m := newTestManager(t, dir, hw)
	m.apply([]link.RadioSetup{one})
	if n := channel(m); n != 1 {
		t.Fatalf("starts on channel %d", n)
	}
	m.each(false)[0].agent.onChannel(3)
	one.Settings.RXLevel = 60 // new settings start the radio again
	m.apply([]link.RadioSetup{one})
	if n := channel(m); n != 3 {
		t.Errorf("channel %d after new settings", n)
	}
	m.stopAll()

	m = newTestManager(t, dir, hw)
	m.apply([]link.RadioSetup{one})
	if n := channel(m); n != 3 {
		t.Errorf("channel %d after a restart", n)
	}
	m.stopAll()

	// A channel that the card does not have, or a damaged file, is ignored.
	for _, bad := range []string{`{"1":9}`, `{"1":-1}`, `null`, `{"1":`} {
		if err := writeFile(filepath.Join(dir, channelsFile), []byte(bad)); err != nil {
			t.Fatal(err)
		}
		m = newTestManager(t, dir, hw)
		m.apply([]link.RadioSetup{one})
		if n := channel(m); n != 1 {
			t.Errorf("%s: channel %d", bad, n)
		}
		m.keepChannel("1", 2) // must not crash
		m.stopAll()
	}
}

func TestSimulationAndRealCardsNeverMix(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	rim, _ := radio.FindProfile("rim-lite")
	sim, _ := radio.FindProfile(radio.ProfileSimulated)
	if _, err := (SimHardware{Parrot: true}).Open(rim, radio.Settings{}, log); err == nil {
		t.Error("a node in simulation opened a real card")
	}
	if _, err := (RealHardware{}).Open(sim, radio.Settings{}, log); err == nil {
		t.Error("a node with real cards opened a simulated one")
	}
}

// hangingPort blocks in SetPTT, as a broken USB card may.
type hangingPort struct {
	*radio.Sim
	hang chan struct{}
}

func (p hangingPort) SetPTT(bool) error { <-p.hang; return nil }

func TestACardThatHangsOnTheAirIsNoticed(t *testing.T) {
	sim := radio.NewSim(radio.SimOptions{})
	defer func() { _ = sim.Close() }()
	p := hangingPort{sim, make(chan struct{})}
	a, err := NewAgent(testIdentity(t), "r", p, time.Minute, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	m := newTestManager(t, t.TempDir(), &cards{})
	done := make(chan struct{})
	close(done)
	m.radios["r"], m.order = &runner{agent: a, port: p, done: done, cancel: func() {}}, []string{"r"}
	a.keyer.frame()
	tick := a.keyer.nextTick()
	go a.keyer.beat(link.Beat{Tick: tick, Spurt: 1})
	for !a.keyer.onAir.Load() {
		time.Sleep(time.Millisecond)
	}
	if !m.Healthy() {
		t.Error("unhealthy although the radio loop has just run")
	}
	a.looped.Store(time.Now().Add(-2 * stuckAfter).UnixNano())
	if m.Healthy() {
		t.Error("a radio stuck on the air was not noticed")
	}
	if s := m.State(); s.Radios[0].Problem == "" {
		t.Error("the state hides that the card hangs")
	}
	close(p.hang)
}

// testIdentity has a key and certificates that work, but no control node.
func testIdentity(t *testing.T) *Identity {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: link.Serial(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	pem, err := link.EncodeKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return &Identity{Address: "127.0.0.1:1", NodeID: "n", Key: string(pem), Certificate: der, CA: der}
}

// The node tries the control node in use twice before it goes on, and keeps the
// list through a restart.
func TestTheNodeGoesRoundTheControlNodes(t *testing.T) {
	id, dir := testIdentity(t), t.TempDir()
	home := link.ControlAddress{Name: "one", Address: id.Address, CA: id.CA}
	other := link.ControlAddress{Name: "two", Address: "127.0.0.1:2", CA: testIdentity(t).CA}
	u, err := newUplink(id, dir, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	at := func() string { x, _ := u.goal(); return x.Address }
	for range 3 {
		u.failed() // there is nowhere to go
	}
	if at() != home.Address {
		t.Fatal("the only control node was given up")
	}
	u.connected()
	u.update([]link.ControlAddress{home, other})
	_, left := u.goal()
	u.failed()
	if at() != home.Address {
		t.Error("the control node was given up after one failure")
	}
	u.failed()
	select {
	case <-left:
	default:
		t.Error("the radios keep their connections to the old control node")
	}
	if at() != other.Address {
		t.Errorf("using %s", at())
	}
	saved, err := LoadIdentity(dir)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := newUplink(saved, dir, slog.New(slog.DiscardHandler)); err != nil || len(again.list) != 2 {
		t.Errorf("the list was not kept: %v", err)
	}
	u.update([]link.ControlAddress{home})
	if at() != home.Address {
		t.Error("the node stays with a control node that has left the cluster")
	}
}
