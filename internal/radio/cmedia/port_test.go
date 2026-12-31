// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// fake is a card made of software.
type fake struct {
	mu      sync.Mutex
	out     byte
	in      byte
	gone    bool
	noWrite bool
	played  []radio.Frame
	stop    chan struct{}
	once    sync.Once
}

var errGone = errors.New("gone")

func (f *fake) SetOutputs(bits, mask byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone || f.noWrite {
		return errGone
	}
	f.out = f.out&^mask | bits&mask
	return nil
}

func (f *fake) Inputs() (byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone {
		return 0, errGone
	}
	return f.in, nil
}

func (f *fake) pace() error {
	select {
	case <-f.stop:
		return errGone
	case <-time.After(radio.FrameDuration):
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone {
		return errGone
	}
	return nil
}

func (f *fake) Capture(x *radio.Frame) error { x[0] = 5; return f.pace() }

func (f *fake) Play(x *radio.Frame) error {
	f.mu.Lock()
	f.played = append(f.played, *x)
	f.mu.Unlock()
	return f.pace()
}

func (f *fake) Stop()              { f.once.Do(func() { close(f.stop) }) }
func (f *fake) Close()             {}
func (f *fake) Describe() []string { return []string{"fake"} }

func (f *fake) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

func (f *fake) keyed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.out&0x04 != 0
}

// loud counts the played frames that are not silent.
func (f *fake) loud() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, x := range f.played {
		if x[0] != 0 {
			n++
		}
	}
	return n
}

func start(t *testing.T, set radio.Settings) (*Port, chan *fake) {
	t.Helper()
	return startCard(t, "rim-lite", set)
}

func startCard(t *testing.T, id string, set radio.Settings) (*Port, chan *fake) {
	t.Helper()
	cards := make(chan *fake, 4)
	profile, ok := radio.FindProfile(id)
	if !ok {
		t.Fatal("no such profile")
	}
	p := newPort(profile, set, func() (hardware, error) {
		select {
		case f := <-cards:
			return f, nil
		default:
			return nil, errGone
		}
	}, slog.New(slog.DiscardHandler))
	t.Cleanup(func() { _ = p.Close() })
	return p, cards
}

// plug connects a card whose last program left it keyed.
func plug(t *testing.T, p *Port, cards chan *fake) *fake {
	t.Helper()
	f := &fake{out: 0x04, stop: make(chan struct{})}
	cards <- f
	wantEvent(t, p, radio.EventDevice, true)
	if f.keyed() {
		t.Fatal("opening the card did not release PTT")
	}
	return f
}

func wantEvent(t *testing.T, p *Port, kind radio.EventKind, on bool) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case e := <-p.Events():
			if e.Kind == kind && e.On == on {
				return
			}
		case <-timeout:
			t.Fatalf("no event %v %v", kind, on)
		}
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("did not happen: %s", what)
}

func TestPTTAndAudioReachTheCard(t *testing.T) {
	p, cards := start(t, radio.Settings{})
	if err := p.SetPTT(true); !errors.Is(err, radio.ErrDeviceLost) || p.PTT() {
		t.Errorf("keying without a card: err = %v, PTT = %v", err, p.PTT())
	}
	f := plug(t, p, cards)
	loud := radio.Frame{100}
	_ = p.Transmit(loud) // not keyed yet, so this must not be heard
	time.Sleep(60 * time.Millisecond)
	if err := p.SetPTT(true); err != nil || !f.keyed() {
		t.Fatalf("err = %v, keyed = %v", err, f.keyed())
	}
	for range 5 {
		_ = p.Transmit(loud)
	}
	eventually(t, "the audio is played", func() bool { return f.loud() == 5 })
	if err := p.SetPTT(false); err != nil || f.keyed() {
		t.Fatalf("err = %v, keyed = %v", err, f.keyed())
	}
}

func TestShortTransmissionsAreNotKeptForLater(t *testing.T) {
	p, cards := start(t, radio.Settings{})
	f := plug(t, p, cards)
	_ = p.SetPTT(true)
	_ = p.Transmit(radio.Frame{100})
	_ = p.SetPTT(false)
	time.Sleep(60 * time.Millisecond)
	_ = p.SetPTT(true)
	time.Sleep(150 * time.Millisecond)
	if n := f.loud(); n != 0 {
		t.Errorf("%d old frames were played in the next transmission", n)
	}
}

func TestSquelchLineAndItsDirection(t *testing.T) {
	for _, high := range []bool{false, true} {
		p, cards := start(t, radio.Settings{SquelchHigh: high})
		idle, busy := byte(0), byte(0x02) // the bit is 1 while the line is low
		if high {
			idle, busy = busy, idle
		}
		f := &fake{in: idle, stop: make(chan struct{})}
		cards <- f
		wantEvent(t, p, radio.EventDevice, true)
		time.Sleep(3 * pollEvery)
		if len(p.Events()) != 0 {
			t.Errorf("high=%v: the squelch opened by itself", high)
		}
		f.set(func() { f.in = busy })
		wantEvent(t, p, radio.EventCOS, true)
		f.set(func() { f.in = idle })
		wantEvent(t, p, radio.EventCOS, false)
	}
}

func TestLostCardIsFoundAgainUnkeyed(t *testing.T) {
	p, cards := start(t, radio.Settings{})
	f := plug(t, p, cards)
	_ = p.SetPTT(true)
	f.set(func() { f.in = 0x02 })
	wantEvent(t, p, radio.EventCOS, true)
	f.set(func() { f.gone = true })
	wantEvent(t, p, radio.EventCOS, false)
	wantEvent(t, p, radio.EventDevice, false)
	if p.PTT() {
		t.Error("a lost card counts as keyed")
	}
	f = plug(t, p, cards)
	time.Sleep(50 * time.Millisecond)
	if f.keyed() || p.PTT() {
		t.Error("the returning card was keyed by itself")
	}
}

func TestFailedReleaseCountsAsKeyed(t *testing.T) {
	p, cards := start(t, radio.Settings{})
	f := plug(t, p, cards)
	_ = p.SetPTT(true)
	f.set(func() { f.noWrite = true })
	if err := p.SetPTT(false); err == nil || !p.PTT() {
		t.Fatalf("err = %v, PTT = %v", err, p.PTT())
	}
	f.set(func() { f.noWrite = false })
	if err := p.SetPTT(false); err != nil || p.PTT() || f.keyed() {
		t.Errorf("err = %v, PTT = %v, keyed = %v", err, p.PTT(), f.keyed())
	}
}

func TestCloseReleasesPTT(t *testing.T) {
	p, cards := start(t, radio.Settings{})
	f := plug(t, p, cards)
	_ = p.SetPTT(true)
	_ = p.Close()
	if f.keyed() {
		t.Error("the card is still keyed")
	}
}

func (f *fake) lines() byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.out & 0xf0
}

// The numbers here come from the card's drawing: GPIO 6 (0x20) pulls pin 8 low
// and GPIO 7 (0x40) pin 14.
func TestChannelLinesOfTheRIMMaxtrac(t *testing.T) {
	p, cards := startCard(t, "rim-maxtrac", radio.Settings{})
	if c := p.Capabilities(); c.Channels != 4 || c.ChannelReadback || c.CTCSS {
		t.Errorf("capabilities: %+v", c)
	}
	f := &fake{out: 0x64, stop: make(chan struct{})} // left keyed on channel 3
	cards <- f
	wantEvent(t, p, radio.EventDevice, true)
	if f.keyed() || f.lines() != 0x20 || p.Channel() != 1 {
		t.Errorf("at the start: outputs %#02x, channel %d", f.out, p.Channel())
	}
	for n, want := range map[int]byte{2: 0x40, 3: 0x60, 4: 0, 1: 0x20} {
		if err := p.SetChannel(n); err != nil || f.lines() != want || p.Channel() != n {
			t.Errorf("channel %d: err = %v, lines %#02x, want %#02x", n, err, f.lines(), want)
		}
	}
	_ = p.SetChannel(2)
	for _, n := range []int{0, -1, 5} {
		if p.SetChannel(n) == nil || p.Channel() != 2 {
			t.Errorf("channel %d was accepted", n)
		}
	}
}

func TestChannelAndPTTDoNotDisturbEachOther(t *testing.T) {
	p, cards := startCard(t, "rim-maxtrac", radio.Settings{})
	f := plug(t, p, cards)
	_ = p.SetChannel(3)
	if err := p.SetPTT(true); !errors.Is(err, radio.ErrChanging) || f.keyed() || p.PTT() {
		t.Fatalf("keyed while the radio was changing channel: err = %v", err)
	}
	time.Sleep(settle)
	if err := p.SetPTT(true); err != nil || !f.keyed() || f.lines() != 0x60 {
		t.Fatalf("err = %v, outputs %#02x", err, f.out)
	}
	if p.SetChannel(1) == nil || f.lines() != 0x60 || p.Channel() != 3 {
		t.Error("the channel changed on the air")
	}
	if err := p.SetPTT(false); err != nil || f.keyed() || f.lines() != 0x60 {
		t.Errorf("err = %v, outputs %#02x", err, f.out)
	}
}

func TestReturningCardGetsItsChannelBack(t *testing.T) {
	p, cards := startCard(t, "rim-maxtrac", radio.Settings{})
	if err := p.SetChannel(2); err != nil { // before the card is found
		t.Fatal(err)
	}
	f := plug(t, p, cards)
	if f.lines() != 0x40 {
		t.Errorf("lines %#02x", f.lines())
	}
	f.set(func() { f.gone = true })
	wantEvent(t, p, radio.EventDevice, false)
	_ = p.SetChannel(3)
	if f = plug(t, p, cards); f.lines() != 0x60 {
		t.Errorf("after its return: lines %#02x", f.lines())
	}
}

// After a failed change nobody knows which channel the radio is on.
func TestFailedChannelChangeOpensTheCardAgain(t *testing.T) {
	p, cards := startCard(t, "rim-maxtrac", radio.Settings{})
	f := plug(t, p, cards)
	time.Sleep(settle)
	f.set(func() { f.noWrite = true })
	if err := p.SetChannel(2); err == nil || p.Channel() != 1 {
		t.Errorf("err = %v, channel %d", err, p.Channel())
	}
	if err := p.SetPTT(true); err == nil {
		t.Error("the radio was keyed on an unknown channel")
	}
	wantEvent(t, p, radio.EventDevice, false)
	if f = plug(t, p, cards); f.lines() != 0x20 {
		t.Errorf("lines %#02x", f.lines())
	}
}

// usb adds a device to a copy of Linux's /sys.
func usb(t *testing.T, sys, bus, name string, attrs map[string]string, sound, hidraw string) {
	t.Helper()
	place := filepath.Join(sys, "devices/pci0000:00/0000:00:14.0", bus, name)
	for _, d := range []string{filepath.Join(place, name+":1.0/sound", sound), filepath.Join(place, name+":1.3/0003:0D8C:013A.0001/hidraw", hidraw)} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range attrs {
		if err := os.WriteFile(filepath.Join(place, k), []byte(v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	links := filepath.Join(sys, "bus/usb/devices")
	if err := os.MkdirAll(links, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(place, filepath.Join(links, name)); err != nil {
		t.Fatal(err)
	}
}

func cm119(serial string) map[string]string {
	a := map[string]string{"idVendor": "0d8c", "idProduct": "013a", "product": "USB PnP Sound Device"}
	if serial != "" {
		a["serial"] = serial
	}
	return a
}

func TestCardsKeepTheirIdentity(t *testing.T) {
	ids := func(sys string) map[string]string {
		m := map[string]string{}
		for _, f := range Scan(sys) {
			m[f.Hidraw] = f.ID
		}
		return m
	}
	before, after := t.TempDir(), t.TempDir()
	usb(t, before, "usb1", "1-1.2", cm119("S1"), "card1", "hidraw0")
	usb(t, before, "usb1", "1-3", cm119(""), "card2", "hidraw1")
	usb(t, before, "usb1", "1-4", map[string]string{"idVendor": "046d"}, "card3", "hidraw2")
	// After a restart, the bus has another number and the first card another
	// port, and Linux has numbered everything differently.
	usb(t, after, "usb3", "3-2", cm119("S1"), "card0", "hidraw0")
	usb(t, after, "usb3", "3-3", cm119(""), "card1", "hidraw1")
	a, b := ids(before), ids(after)
	if len(a) != 2 || a["hidraw0"] != b["hidraw0"] || a["hidraw1"] != b["hidraw1"] || a["hidraw0"] == a["hidraw1"] {
		t.Errorf("before: %v, after: %v", a, b)
	}

	moved := t.TempDir()
	usb(t, moved, "usb1", "1-4", cm119(""), "card1", "hidraw1")
	if ids(moved)["hidraw1"] == a["hidraw1"] {
		t.Error("a card without a serial number was accepted in another port")
	}

	twins := t.TempDir()
	usb(t, twins, "usb1", "1-1", cm119("S1"), "card1", "hidraw0")
	usb(t, twins, "usb1", "1-2", cm119("S1"), "card2", "hidraw1")
	for _, id := range ids(twins) {
		if id == a["hidraw0"] {
			t.Error("two cards with the same serial number are not told apart")
		}
	}
}
