// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/opus"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// These tests run the firmware of the ESP32-S3 radio node in Espressif's
// emulator, against this control node. They need qemu-system-xtensa from ESP-IDF,
// and LFM_ESP32_FLASH must name the image that "firmware/esp32-s3/build.sh
// emulator" makes.

// esp32 is an emulated board with its console.
type esp32 struct {
	t       *testing.T
	monitor string
	console net.Conn

	mu  sync.Mutex
	log strings.Builder
}

func startESP32(t *testing.T) *esp32 {
	t.Helper()
	image := os.Getenv("LFM_ESP32_FLASH")
	if image == "" {
		t.Skip("LFM_ESP32_FLASH does not name an image")
	}
	qemu, err := exec.LookPath("qemu-system-xtensa")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	flash, err := os.ReadFile(image) //nolint:gosec // whoever runs the test chooses it
	if err != nil {
		t.Fatal(err)
	}
	// The chip's own settings: a revision that the firmware accepts.
	efuse := make([]byte, 1024)
	for i, b := range map[int]byte{38: 0x0c} {
		efuse[i] = b
	}
	for name, b := range map[string][]byte{"flash": flash, "efuse": efuse} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	socket := func(name string) string { return filepath.Join(dir, name) }
	cmd := exec.CommandContext(ctx, qemu, "-display", "none", "-machine", "esp32s3", //nolint:gosec // the emulator found above
		"-drive", "file="+socket("flash")+",if=mtd,format=raw",
		"-drive", "file="+socket("efuse")+",if=none,format=raw,id=efuse",
		"-global", "driver=nvram.esp32s3.efuse,property=drive,value=efuse",
		"-global", "driver=timer.esp32s3.timg,property=wdt_disable,value=true",
		"-nic", "user,model=open_eth,id=cable",
		"-serial", "unix:"+socket("console")+",server=on,wait=on",
		"-monitor", "unix:"+socket("monitor")+",server=on,wait=off")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	b := &esp32{t: t, monitor: socket("monitor")}
	done := make(chan struct{})
	t.Cleanup(func() {
		cancel()
		_ = cmd.Wait()
		if b.console != nil {
			<-done
		}
		if t.Failed() {
			t.Logf("the board said:\n%s", b.said())
		}
	})
	within(t, 10*time.Second, "the emulator starts", func() bool {
		b.console, err = net.Dial("unix", socket("console")) //nolint:noctx // a local socket
		return err == nil
	})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := b.console.Read(buf)
			b.mu.Lock()
			b.log.Write(buf[:n])
			b.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return b
}

func (b *esp32) said() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.log.String()
}

// next returns a check that the board says text from now on.
func (b *esp32) next(text string) func() bool {
	start := len(b.said())
	return func() bool { return strings.Contains(b.said()[start:], text) }
}

func (b *esp32) enter(command string) {
	b.t.Helper()
	// In pieces, because the emulated serial port has a small buffer.
	for text := command + "\n"; text != ""; {
		n := min(len(text), 64)
		if _, err := b.console.Write([]byte(text[:n])); err != nil {
			b.t.Fatal(err)
		}
		text = text[n:]
		time.Sleep(10 * time.Millisecond)
	}
}

func (b *esp32) cable(on bool) {
	b.t.Helper()
	c, err := net.Dial("unix", b.monitor) //nolint:noctx // a local socket
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	word := map[bool]string{true: "on", false: "off"}[on]
	if _, err := fmt.Fprintf(c, "set_link cable %s\n", word); err != nil {
		b.t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
}

func within(t *testing.T, d time.Duration, what string, ok func() bool) {
	t.Helper()
	start := time.Now()
	for time.Since(start) < d {
		if ok() {
			t.Logf("after %v: %s", time.Since(start).Round(time.Millisecond), what)
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("this did not happen in %v: %s", d, what)
}

func TestESP32Node(t *testing.T) {
	for _, udp := range []bool{true, false} {
		t.Run(map[bool]string{true: "UDP", false: "UDP is blocked"}[udp], func(t *testing.T) {
			t.Parallel()
			testESP32Node(t, udp)
		})
	}
}

func testESP32Node(t *testing.T, udp bool) {
	b := startESP32(t)
	s, stopServer := startServer(t)
	if !udp {
		s.cfg.MediaPort = 9 // nothing answers there
	}
	s.change(t, store.Change{AddNode: &store.Node{ID: "esp", Name: "esp"}})
	direct := s.cfg.NodeHost
	s.cfg.NodeHost = strings.Replace(direct, "127.0.0.1", "10.0.2.2", 1) // this computer, as the board sees it
	code := s.testCode(t, "esp")
	s.cfg.NodeHost = direct
	within(t, 30*time.Second, "the board starts", b.next("not enrolled yet"))
	within(t, 30*time.Second, "it has an address", func() bool { return strings.Contains(b.said(), "address 10.0.2.") })

	e, err := link.ParseEnrolment(code)
	if err != nil {
		t.Fatal(err)
	}
	e.CAHash = make([]byte, 32)
	refused := b.next("Not enrolled: the control node does not answer, or it is not the one")
	b.enter("enrol " + e.String())
	within(t, 30*time.Second, "a control node with another certificate is refused", refused)
	b.enter("enrol " + code)
	within(t, 60*time.Second, "the board enrols", b.next("Enrolled."))

	s.change(t, store.Change{AddRadio: &store.Radio{
		ID: "r1", Name: "r1", Network: store.NetworkRHA68, Talkgroup: "tg", Node: "esp",
		Interface: &radio.Settings{Card: "esp32-s3", Profile: "cm119-allstar", RXLevel: 45, TXLevel: 35},
	}})
	online := func() bool {
		_, st, ok := s.radioStatus("r1")
		return ok && st.DeviceOK && (!udp || s.overUDP("r1"))
	}
	within(t, 60*time.Second, "the radio is online after the board has started again", online)
	if !strings.Contains(b.said(), "levels 45 and 35") {
		t.Error("the board did not get the levels")
	}

	u := joinUser(t, s, "u")
	keyed := func() bool { _, st, _ := s.radioStatus("r1"); return st.Transmitting }
	speak := func(what string) (stop func()) {
		t.Helper()
		end := talk(t, s, "u")
		within(t, 3*time.Second, what, keyed)
		return func() {
			end()
			s.hub.Release("tg", "u")
		}
	}
	stop := speak("the radio is keyed")
	time.Sleep(3 * time.Second)
	sent := b.next("was sent")
	stop()
	within(t, 3*time.Second, "the radio is released", func() bool { return !keyed() })
	within(t, time.Second, "the radio was sent speech", sent)
	said := b.said()
	var frames, loud int
	if _, err := fmt.Sscanf(said[strings.LastIndex(said, "was sent"):], "was sent %d frames with sound, loudness %d", &frames, &loud); err != nil {
		t.Error(err)
	}
	// talk sends a tone of the same loudness as the simulated radio.
	if frames < 130 || frames > 175 || math.Abs(float64(loud)-6950) > 700 {
		t.Errorf("the radio was sent %d frames with loudness %d", frames, loud)
	}

	// The simulated radio now receives a call of 2 seconds.
	before := u.count()
	time.Sleep(3800 * time.Millisecond)
	u.mu.Lock()
	got := u.packets[before:]
	u.mu.Unlock()
	dec, err := opus.NewDecoderWithOutput(radio.SampleRate, 1)
	if err != nil {
		t.Fatal(err)
	}
	var sound []radio.Frame
	pcm := make([]int16, 6*radio.FrameSamples)
	for _, p := range got {
		n, err := dec.DecodeToInt16(p, pcm)
		if err != nil {
			t.Error(err)
			continue
		}
		for i := 0; i+radio.FrameSamples <= n; i += radio.FrameSamples {
			sound = append(sound, radio.Frame(pcm[i:i+radio.FrameSamples]))
		}
	}
	if l := loudness(sound); len(sound) < 90 || len(sound) > 105 || math.Abs(l-6950) > 700 {
		t.Errorf("the user heard %d frames with loudness %.0f", len(sound), l)
	}

	s.change(t, store.Change{AddUser: &store.User{
		ID: "radios", Name: "R", Email: "r@example.com", Phone: "1", Handle: "radios", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager}},
	}})
	if code, text := adminCall(t, s, "GET", "/api/admin/nodes/report?node=esp", ""); code != 200 || !strings.Contains(text, "keyed 1 times, 1 calls received") {
		t.Errorf("report: %d %s", code, text)
	}

	timedOut := b.next("stopped transmitting: time-out timer")
	stop = speak("it is keyed again")
	within(t, 8*time.Second, "the board's own timer of 6 s cuts the transmission", timedOut)
	stop()
	time.Sleep(4 * time.Second)

	stop = speak("it is keyed before the cable is pulled")
	time.Sleep(time.Second)
	released := b.next("stopped transmitting")
	b.cable(false)
	within(t, 2*time.Second, "PTT falls without the cable", released)
	stop()
	time.Sleep(time.Second)
	b.cable(true)
	time.Sleep(16 * time.Second) // until both ends have noticed
	within(t, 60*time.Second, "the radio is back by itself", online)

	stop = speak("it is keyed before the program fails")
	time.Sleep(500 * time.Millisecond)
	restarted := b.next("LFMconnect radio node")
	b.enter("fault crash")
	within(t, 15*time.Second, "the board starts again after a crash", restarted)
	stop()
	time.Sleep(6 * time.Second)
	within(t, 60*time.Second, "the radio is back after the crash", online)

	stop = speak("it is keyed before the control node stops")
	time.Sleep(time.Second)
	released = b.next("stopped transmitting")
	stopServer()
	within(t, 2*time.Second, "PTT falls without the control node", released)
	stop()
}
