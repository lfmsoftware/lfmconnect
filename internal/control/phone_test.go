// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/phone"
)

// testPhone is the phone apps' core with a simulated screen, microphone and
// loudspeaker.
type testPhone struct {
	*phone.Client

	mu        sync.Mutex
	link      int
	state     viewState
	permits   int
	refusals  []string
	cuts      int
	signedOut bool
	session   string
	played    [][]byte
}

func (p *testPhone) set(f func()) { p.mu.Lock(); defer p.mu.Unlock(); f() }

func (p *testPhone) LinkChanged(link int) { p.set(func() { p.link = link }) }
func (p *testPhone) StateChanged(s string) {
	p.set(func() { p.state = viewState{}; _ = json.Unmarshal([]byte(s), &p.state) })
}
func (p *testPhone) TalkPermitted()          { p.set(func() { p.permits++ }) }
func (p *testPhone) TalkRefused(r string)    { p.set(func() { p.refusals = append(p.refusals, r) }) }
func (p *testPhone) TalkCut()                { p.set(func() { p.cuts++ }) }
func (p *testPhone) Refused(r string)        { p.set(func() { p.refusals = append(p.refusals, r) }) }
func (p *testPhone) SignedOut()              { p.set(func() { p.signedOut = true }) }
func (p *testPhone) SessionChanged(s string) { p.set(func() { p.session = s }) }

func (p *testPhone) is(f func() bool) func() bool {
	return func() bool { p.mu.Lock(); defer p.mu.Unlock(); return f() }
}

func newPhone(t *testing.T, s *Server, handle string) *testPhone {
	t.Helper()
	p := &testPhone{}
	var err error
	if p.Client, err = phone.NewClient(s.cfg.WebAddr, p); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the certificate is refused", func() bool {
		if p.Login(handle, testPassword, "", "Test phone") == nil {
			t.Fatal("signed in although the certificate is not trusted")
		}
		return p.UntrustedCertificate() != ""
	})
	p.TrustCertificate(p.UntrustedCertificate())
	if err := p.Login(handle, testPassword, "", "Test phone"); err != nil {
		t.Fatal(err)
	}
	if days := time.Until(time.Unix(p.SessionExpires(), 0)).Hours() / 24; days < 29 || days > 31 {
		t.Errorf("the sign-in lasts %.1f days, want 30", days)
	}
	p.Start()
	done := make(chan struct{})
	stop := make(chan struct{})
	go func() { // the loudspeaker
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if !p.WaitAudio(50) {
				continue
			}
			for next := time.Now(); ; next = next.Add(20 * time.Millisecond) {
				time.Sleep(time.Until(next))
				f := p.ReadAudio()
				if f == nil {
					break
				}
				p.set(func() { p.played = append(p.played, f) })
			}
		}
	}()
	t.Cleanup(func() { p.Stop(); close(stop); <-done })
	eventually(t, handle+" is connected", p.is(func() bool { return p.link == phone.LinkConnected && len(p.state.Talkgroups) == 1 }))
	time.Sleep(300 * time.Millisecond) // the audio connection follows
	return p
}

// speak holds the button and says a tone until the returned function is called.
func (p *testPhone) speak() (stop func()) {
	p.Press("tg")
	held, quit := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(quit)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		released := false
		for n := 0; ; <-tick.C {
			select {
			case <-held:
				if !released {
					released = true
					p.Release()
				}
			default:
				p.Hold()
			}
			b := make([]byte, 1920)
			for i := 0; i < len(b); i += 2 {
				v := int16(0.3 * 32767 * math.Sin(2*math.Pi*440*float64(n)/48000))
				binary.LittleEndian.PutUint16(b[i:], uint16(v)) //nolint:gosec // that is the format
				n++
			}
			if !p.WriteMic(b) && released {
				return
			}
		}
	}()
	return func() { close(held); <-quit }
}

func (p *testPhone) loudFrames() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, f := range p.played {
		sum := 0.0
		for i := 0; i < len(f); i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(f[i:]))) //nolint:gosec // that is the format
			sum += v * v
		}
		if level := math.Sqrt(sum / 960); level > 5000 && level < 9000 {
			n++
		}
	}
	return n
}

func TestPhonesTalkToEachOther(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := newPhone(t, s, "anna"), newPhone(t, s, "bo")
	for i, turn := range [][2]*testPhone{{anna, bo}, {bo, anna}} {
		from, to := turn[0], turn[1]
		stop := from.speak()
		eventually(t, "the talker is permitted", from.is(func() bool { return from.permits == 1 }))
		time.Sleep(time.Second)
		stop()
		eventually(t, "the talkgroup is idle", to.is(func() bool { return to.state.Talkgroups[0].Talker == "" }))
		time.Sleep(200 * time.Millisecond)
		if n := to.loudFrames(); n < 40 || n > 65 {
			t.Errorf("turn %d: the other phone played %d loud frames, want about 50", i, n)
		}
		if from.cuts != 0 || len(from.refusals) != 0 {
			t.Errorf("turn %d: cuts %d, refusals %v", i, from.cuts, from.refusals)
		}
	}
}

func TestPhoneShowsLocationOrRole(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := newPhone(t, s, "anna"), newPhone(t, s, "bo")
	seen := func(want string) func() bool {
		return bo.is(func() bool {
			for _, x := range bo.state.Talkgroups[0].Terminals {
				if !x.Self {
					return x.Place == want
				}
			}
			return false
		})
	}
	anna.SetPlace("Station 2")
	eventually(t, "bo sees the place", seen("Station 2"))
	anna.Stop()
	anna.Start()
	eventually(t, "bo sees it after a new connection", seen("Station 2"))
	anna.SetPlace("")
	eventually(t, "bo sees that it is cleared", seen(""))
}

func TestPhoneIsHeardOnTheRadio(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	sim := startNode(t, s, "r1", time.Minute)
	anna := newPhone(t, s, "anna")
	stop := anna.speak()
	eventually(t, "the radio is keyed", sim.PTT)
	time.Sleep(500 * time.Millisecond)
	stop()
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	audio, _ := sim.Transmitted()
	if got := loudness(audio); len(audio) < 20 || got < 4000 || got > 10000 {
		t.Errorf("transmitted %d frames at level %.0f", len(audio), got)
	}
	sim.Call(true)
	eventually(t, "the phone sees the radio", anna.is(func() bool { return anna.state.Talkgroups[0].ByRadio }))
	sim.Call(false)
}

func TestPhoneIsToldBusy(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := newPhone(t, s, "anna"), newPhone(t, s, "bo")
	stop := anna.speak()
	eventually(t, "anna may talk", anna.is(func() bool { return anna.permits == 1 }))
	bo.Press("tg")
	eventually(t, "bo is refused", bo.is(func() bool {
		return len(bo.refusals) == 1 && strings.Contains(bo.refusals[0], "someone else")
	}))
	stop()
	eventually(t, "the talkgroup is idle", bo.is(func() bool { return bo.state.Talkgroups[0].Talker == "" }))
	time.Sleep(100 * time.Millisecond)
	if bo.permits != 0 {
		t.Error("bo got the turn without pressing again")
	}
}

// A frozen screen must not leave a transmitter on.
func TestTurnEndsWhenTheButtonIsNoLongerConfirmed(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	sim := startNode(t, s, "r1", time.Minute)
	anna := newPhone(t, s, "anna")
	anna.Press("tg") // and no Hold after this
	eventually(t, "the radio is keyed", sim.PTT)
	start := time.Now()
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Errorf("released after %v", d)
	}
	eventually(t, "the screen is told", anna.is(func() bool { return anna.cuts == 1 }))
}

func TestPhoneQuickSecondPress(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	anna := newPhone(t, s, "anna")
	for range 5 {
		anna.speak()()
	}
	stop := anna.speak()
	eventually(t, "anna may talk", anna.is(func() bool { return anna.state.Talkgroups[0].Mine }))
	time.Sleep(1200 * time.Millisecond)
	anna.mu.Lock()
	if anna.cuts != 0 || len(anna.refusals) != 0 || !anna.state.Talkgroups[0].Mine {
		t.Errorf("cuts %d, refusals %v", anna.cuts, anna.refusals)
	}
	anna.mu.Unlock()
	stop()
}

func TestPhoneReconnectsAndSignsOut(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	anna := newPhone(t, s, "anna")
	drop := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for b := range s.browsers {
			b.cancel(nil)
		}
	}
	drop()
	eventually(t, "it is offline", anna.is(func() bool { return anna.link != phone.LinkConnected }))
	eventually(t, "it is back", anna.is(func() bool { return anna.link == phone.LinkConnected }))
	sess, ok := s.sessions.Get(anna.Session())
	if !ok {
		t.Fatal("the session is missing")
	}
	if _, err := s.endSession(sess.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "it is signed out", anna.is(func() bool { return anna.signedOut }))
	if anna.Session() != "" {
		t.Error("the old session was kept")
	}
}

// trustToo lets the phone accept the test certificate of another control node.
func (p *testPhone) trustToo(t *testing.T, s *Server) {
	t.Helper()
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true}} //nolint:gosec // to read a test certificate
	conn, err := d.DialContext(t.Context(), "tcp", s.cfg.WebAddr)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(conn.(*tls.Conn).ConnectionState().PeerCertificates[0].Raw)
	_ = conn.Close()
	p.TrustCertificate(hex.EncodeToString(sum[:]))
}

func (p *testPhone) connectedTo(name string) func() bool {
	return p.is(func() bool { return p.link == phone.LinkConnected && p.state.Node == name })
}

func TestAPhoneGoesOnToAnotherControlNode(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	anna := newPhone(t, c.main, "anna")
	anna.trustToo(t, c.other)
	eventually(t, "the app has the list and a pass to keep", anna.is(func() bool {
		return strings.Contains(anna.session, "lfmp1.") && strings.Contains(anna.session, c.other.webAddress())
	}))
	stop := anna.speak()
	eventually(t, "anna talks", anna.is(func() bool { return anna.permits == 1 }))
	c.stopMain()
	eventuallyIn(t, 20*time.Second, "the phone is on the other control node", anna.connectedTo("two"))
	if !anna.is(func() bool { return anna.cuts == 1 && anna.permits == 1 && anna.state.Talkgroups[0].Talker == "" })() {
		t.Error("anna's turn went on by itself on the other control node")
	}
	stop()
	time.Sleep(300 * time.Millisecond) // the audio connection follows
	stop = anna.speak()
	eventually(t, "anna talks on the other control node", anna.is(func() bool { return anna.permits == 2 }))
	stop()

	// The app starts again while the first control node is still gone.
	kept := anna.Session()
	anna.Stop()
	anna.SetSession(kept)
	anna.Start()
	eventuallyIn(t, 20*time.Second, "the phone finds the other control node after a restart", anna.connectedTo("two"))

	// Signing out works also there.
	if err := anna.Logout(); err != nil {
		t.Fatal(err)
	}
	if len(c.other.sessions.List()) != 0 {
		t.Error("the sign-in is still there")
	}
	if anna.Session() != "" {
		t.Error("the phone still has the sign-in")
	}
}

// Only the control node where the user signed in can end the sign-in, because
// a phone may have been off for longer than its pass works.
func TestAPhoneWithAnOldPassKeepsItsSignIn(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	anna := newPhone(t, c.main, "anna")
	anna.trustToo(t, c.other)
	eventually(t, "the app has a pass to keep", anna.is(func() bool { return strings.Contains(anna.session, "lfmp1.") }))
	anna.Stop()
	c.stopMain()
	anna.SetSession(strings.Replace(anna.Session(), "lfmp1.", "lfmp1.x", 1))
	anna.Start()
	eventuallyIn(t, 20*time.Second, "the user is told", anna.is(func() bool { return len(anna.refusals) > 0 }))
	if anna.Session() == "" || anna.signedOut {
		t.Error("the phone signed out")
	}
	if strings.Contains(anna.Session(), "lfmp1.") {
		t.Error("the phone still uses the old pass")
	}
}
