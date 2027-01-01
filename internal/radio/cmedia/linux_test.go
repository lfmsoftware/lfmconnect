//go:build linux && (amd64 || arm64)

// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"cmp"
	"encoding/binary"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

func realPort(t *testing.T, id string, set radio.Settings) *Port {
	t.Helper()
	profile, _ := radio.FindProfile(cmp.Or(set.Profile, "rim-lite"))
	set.Card = id
	p := New("/sys", "/dev", profile, set, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	t.Cleanup(func() { _ = p.Close() })
	wantEvent(t, p, radio.EventDevice, true)
	return p
}

func sine(n int) int16 {
	return int16(10000 * math.Sin(2*math.Pi*1000*float64(n)/radio.SampleRate))
}

func rms(s []int16) float64 {
	sum := 0.0
	for _, v := range s {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(max(1, len(s))))
}

func TestUSBCardWorksWithLinuxDrivers(t *testing.T) {
	e, id := newEmulator(t, 0)
	e.mu.Lock()
	e.capture = sine
	e.out = [4]byte{0, 0x04, 0x04, 0} // left keyed by an earlier program
	e.mu.Unlock()
	p := realPort(t, id, radio.Settings{RXLevel: 50, TXLevel: 25})
	if e.keyed() {
		t.Fatal("opening the card did not release PTT")
	}

	// Received audio.
	var got []int16
	timeout := time.After(5 * time.Second)
	for len(got) < radio.SampleRate/2 {
		select {
		case f := <-p.Receive():
			got = append(got, f[:]...)
		case <-timeout:
			t.Fatalf("received only %d samples", len(got))
		}
	}
	if r := rms(got[radio.SampleRate/10:]); r < 6900 || r > 7300 {
		t.Errorf("received sound at %.0f, want about 7070", r)
	}

	// Squelch.
	e.mu.Lock()
	e.in = 0x02
	e.mu.Unlock()
	wantEvent(t, p, radio.EventCOS, true)
	e.mu.Lock()
	e.in = 0
	e.mu.Unlock()
	wantEvent(t, p, radio.EventCOS, false)

	// Transmitting.
	if err := p.SetPTT(true); err != nil || !e.keyed() {
		t.Fatalf("keying: err = %v, keyed = %v", err, e.keyed())
	}
	e.mu.Lock()
	e.played = nil
	e.mu.Unlock()
	tick := time.NewTicker(radio.FrameDuration)
	defer tick.Stop()
	for i := range 50 {
		var f radio.Frame
		for j := range f {
			f[j] = sine(i*radio.FrameSamples + j)
		}
		_ = p.Transmit(f)
		<-tick.C
	}
	time.Sleep(200 * time.Millisecond)
	if err := p.SetPTT(false); err != nil || e.keyed() {
		t.Fatalf("releasing: err = %v, keyed = %v", err, e.keyed())
	}
	e.mu.Lock()
	first, last := -1, 0
	for i, v := range e.played {
		if v != 0 {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		t.Fatal("no sound reached the card")
	}
	sent := e.played[first : last+1]
	if n := len(sent); n < 47000 || n > 49000 || rms(sent) < 6900 || rms(sent) > 7300 {
		t.Errorf("the card played %d samples at %.0f, want about 48000 at 7070", n, rms(sent))
	}
	t.Logf("sound left the card %d ms after keying", first/48)
	if e.right {
		t.Error("the right channel is not silent")
	}
	// The path from the receiver straight to the transmitter must be muted.
	if v := e.controls[13<<8|1]; len(v) != 1 || v[0] != 1 {
		t.Errorf("the side tone is not muted: %v", v)
	}
	vol := func(key uint16) int16 { return int16(binary.LittleEndian.Uint16(append(e.controls[key], 0, 0))) } //nolint:gosec // test data
	if l := vol(9<<8 | 2); l >= vol(10<<8|2) {
		t.Errorf("levels: transmit %d, receive %d; want transmit lower", l, vol(10<<8|2))
	}
	e.mu.Unlock()
	t.Log(strings.Join(p.Report(), "\n"))
}

func TestUSBCardChangesChannel(t *testing.T) {
	e, id := newEmulator(t, 4)
	p := realPort(t, id, radio.Settings{Profile: "rim-maxtrac"})
	// The chip drives a line only if the third byte makes it an output.
	pulled := func() byte {
		e.mu.Lock()
		defer e.mu.Unlock()
		return e.out[1] & e.out[2]
	}
	for n, want := range map[int]byte{1: 0x20, 2: 0x40, 3: 0x60, 4: 0} {
		if err := p.SetChannel(n); err != nil || pulled() != want {
			t.Errorf("channel %d: err = %v, lines %#02x, want %#02x", n, err, pulled(), want)
		}
	}
	_ = p.SetChannel(3)
	time.Sleep(settle)
	if err := p.SetPTT(true); err != nil || pulled() != 0x64 {
		t.Errorf("keying: err = %v, lines %#02x", err, pulled())
	}
	if err := p.SetPTT(false); err != nil || pulled() != 0x60 {
		t.Errorf("releasing: err = %v, lines %#02x", err, pulled())
	}
}

func TestUSBCardIsUnpluggedAndReturns(t *testing.T) {
	e, id := newEmulator(t, 1)
	p := realPort(t, id, radio.Settings{})
	if err := p.SetPTT(true); err != nil {
		t.Fatal(err)
	}
	_ = e.conn.Close()
	detach(1)
	wantEvent(t, p, radio.EventDevice, false)
	if p.PTT() {
		t.Error("the lost card counts as keyed")
	}
	time.Sleep(time.Second)
	e, err := attach(1)
	if err != nil {
		t.Fatal(err)
	}
	wantEvent(t, p, radio.EventDevice, true)
	if e.keyed() {
		t.Error("the returning card is keyed")
	}
}

// TestHelperKeysTheCard is a program that is killed by the tests below.
func TestHelperKeysTheCard(t *testing.T) {
	id := os.Getenv("LFM_TEST_KEY")
	if id == "" {
		t.Skip("only for other tests")
	}
	p := realPort(t, id, radio.Settings{})
	if err := p.SetPTT(true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Minute)
}

func helper(t *testing.T, e *emulator, id string) *exec.Cmd {
	t.Helper()
	c := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperKeysTheCard$") //nolint:gosec // this program
	c.Env = append(os.Environ(), "LFM_TEST_KEY="+id)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the helper keys the card", e.keyed)
	time.Sleep(300 * time.Millisecond)
	return c
}

func (e *emulator) quietFor() time.Duration {
	e.mu.Lock()
	defer e.mu.Unlock()
	return time.Since(e.playedAt)
}

func TestReleaseAfterTheProgramWasKilled(t *testing.T) {
	e, id := newEmulator(t, 2)
	c := helper(t, e, id)
	_ = c.Process.Kill()
	_ = c.Wait()
	time.Sleep(300 * time.Millisecond)
	if !e.keyed() {
		t.Log("the card released PTT by itself, which the real chip is not known to do")
	}
	if q := e.quietFor(); q < 200*time.Millisecond {
		t.Errorf("sound still flowed %v ago, so a card's pulse detector would not notice the crash", q)
	}
	profile, _ := radio.FindProfile("rim-lite")
	if err := Release("/sys", "/dev", id, profile); err != nil || e.keyed() {
		t.Errorf("Release: err = %v, keyed = %v", err, e.keyed())
	}
}

func TestSoundStopsWhenTheProgramHangs(t *testing.T) {
	e, id := newEmulator(t, 3)
	c := helper(t, e, id)
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	if err := c.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	time.Sleep(600 * time.Millisecond)
	if q := e.quietFor(); q < 300*time.Millisecond {
		t.Errorf("sound still flowed %v ago, so a card's pulse detector would not notice the hang", q)
	}
}
