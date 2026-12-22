//go:build linux && (amd64 || arm64)

// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// emulator is a CM119 chip made of software. Linux sees it as a real USB
// device, through its USB/IP driver, so its own sound and HID drivers are part
// of the test. Its descriptors are written after those of the real chip.
type emulator struct {
	conn *os.File

	mu       sync.Mutex
	out      [4]byte // the latest output report
	in       byte    // the input lines
	played   []int16 // left channel
	playedAt time.Time
	right    bool // the right channel was not silent
	capture  func(n int) int16
	n        int
	controls map[uint16][]byte // mixer settings, by unit and selector
	writes   int
}

func (e *emulator) keyed() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.out[1]&e.out[2]&0x04 != 0
}

func le(v int) []byte { return []byte{byte(v), byte(v >> 8)} } //nolint:gosec // test data

func joined(parts ...[]byte) []byte {
	var b []byte
	for _, p := range parts {
		b = append(b, p...)
	}
	return b
}

var hidReport = []byte{
	0x05, 0x0c, 0x09, 0x01, 0xa1, 0x01, 0x15, 0x00, 0x25, 0x01, 0x09, 0xe9, 0x09, 0xea, 0x75, 0x01, 0x95, 0x02, 0x81, 0x02,
	0x09, 0xe2, 0x09, 0x00, 0x81, 0x06, 0x09, 0x00, 0x95, 0x04, 0x81, 0x02, 0x26, 0xff, 0x00, 0x09, 0x00, 0x75, 0x08, 0x95,
	0x03, 0x81, 0x02, 0x09, 0x00, 0x95, 0x04, 0x91, 0x02, 0xc0,
}

func descriptors() (device, config []byte) {
	device = []byte{18, 1, 0x10, 1, 0, 0, 0, 8, 0x8c, 0x0d, 0x3a, 0x01, 0, 1, 1, 2, 0, 1}
	iface := func(n, alt, eps, class, sub byte) []byte { return []byte{9, 4, n, alt, eps, class, sub, 0, 0} }
	units := joined(
		[]byte{12, 0x24, 2, 1, 0x01, 0x01, 0, 2, 3, 0, 0, 0}, // from USB, stereo
		[]byte{12, 0x24, 2, 2, 0x01, 0x02, 0, 1, 1, 0, 0, 0}, // microphone
		[]byte{9, 0x24, 3, 6, 0x01, 0x03, 0, 9, 0},           // speaker
		[]byte{9, 0x24, 3, 7, 0x01, 0x01, 0, 8, 0},           // to USB
		[]byte{7, 0x24, 5, 8, 1, 10, 0},                      // selector
		[]byte{10, 0x24, 6, 9, 15, 1, 0x01, 0x02, 0x02, 0},   // speaker mute and volume
		[]byte{9, 0x24, 6, 10, 2, 1, 0x43, 0x00, 0},          // capture mute, volume and boost
		[]byte{9, 0x24, 6, 13, 2, 1, 0x03, 0x00, 0},          // microphone straight to speaker
		[]byte{13, 0x24, 4, 15, 2, 1, 13, 2, 3, 0, 0, 0, 0},  // mixer
	)
	header := joined([]byte{10, 0x24, 1, 0x00, 0x01}, le(10+len(units)), []byte{2, 1, 2})
	stream := func(n, terminal, channels, ep, attr byte, size int) []byte {
		return joined(
			iface(n, 0, 0, 1, 2), iface(n, 1, 1, 1, 2),
			[]byte{7, 0x24, 1, terminal, 1, 1, 0},
			[]byte{14, 0x24, 2, 1, channels, 2, 16, 2, 0x80, 0xbb, 0x00, 0x44, 0xac, 0x00},
			[]byte{9, 5, ep, attr}, le(size), []byte{1, 0, 0},
			[]byte{7, 0x25, 1, 1, 1, 1, 0},
		)
	}
	body := joined(
		iface(0, 0, 0, 1, 1), header, units,
		stream(1, 1, 2, 0x01, 0x09, 200), stream(2, 7, 1, 0x82, 0x0d, 100),
		iface(3, 0, 1, 3, 0), []byte{9, 0x21, 0, 1, 0, 1, 0x22}, le(len(hidReport)),
		[]byte{7, 5, 0x87, 3, 4, 0, 2},
	)
	return device, joined([]byte{9, 2}, le(9+len(body)), []byte{4, 1, 0, 0x80, 50}, body)
}

// attach plugs the emulator into the given port of Linux's virtual USB hub.
func attach(port int) (*emulator, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	kernel := os.NewFile(uintptr(fds[1]), "kernel")
	defer func() { _ = kernel.Close() }()
	e := &emulator{conn: os.NewFile(uintptr(fds[0]), "emulator"), controls: map[uint16][]byte{}, capture: func(int) int16 { return 0 }}
	const fullSpeed = 2
	err = os.WriteFile("/sys/devices/platform/vhci_hcd.0/attach", fmt.Appendf(nil, "%d %d %d %d", port, fds[1], 0x10001+port, fullSpeed), 0)
	if err != nil {
		return nil, err
	}
	go e.serve()
	return e, nil
}

func detach(port int) {
	_ = os.WriteFile("/sys/devices/platform/vhci_hcd.0/detach", fmt.Appendf(nil, "%d", port), 0)
}

// serve answers the kernel's requests. The format is described in the kernel's
// Documentation/usb/usbip_protocol.rst.
func (e *emulator) serve() {
	var (
		mu      sync.Mutex
		waiting = map[uint32]bool{}      // requests without an answer yet
		next    = map[uint32]time.Time{} // when each audio endpoint is free
	)
	be := binary.BigEndian
	reply := func(head, data []byte) {
		_, _ = e.conn.Write(append(head, data...))
	}
	for {
		h := make([]byte, 48)
		if _, err := io.ReadFull(e.conn, h); err != nil {
			return
		}
		cmd, seq, dir, ep := be.Uint32(h), be.Uint32(h[4:]), be.Uint32(h[12:]), be.Uint32(h[16:])
		r := make([]byte, 48)
		be.PutUint32(r, cmd+2)
		be.PutUint32(r[4:], seq)
		if cmd == 2 { // cancel an earlier request
			mu.Lock()
			if old := be.Uint32(h[20:]); waiting[old] {
				delete(waiting, old)
				be.PutUint32(r[20:], 0xffffffff-uint32(syscall.ECONNRESET)+1)
			}
			reply(r, nil)
			mu.Unlock()
			continue
		}
		length, packets := int(be.Uint32(h[24:])), int(int32(be.Uint32(h[32:]))) //nolint:gosec // test data
		var data []byte
		if dir == 0 {
			data = make([]byte, length)
			_, _ = io.ReadFull(e.conn, data)
		}
		iso := make([]byte, 16*max(packets, 0))
		_, _ = io.ReadFull(e.conn, iso)

		mu.Lock()
		waiting[seq] = true
		mu.Unlock()
		finish := func(in []byte, n int, delay time.Duration) {
			time.AfterFunc(delay, func() {
				mu.Lock()
				defer mu.Unlock()
				if !waiting[seq] {
					return // cancelled
				}
				delete(waiting, seq)
				be.PutUint32(r[24:], uint32(n)) //nolint:gosec // test data
				be.PutUint32(r[32:], be.Uint32(h[32:]))
				reply(r, append(in, iso...))
			})
		}
		switch ep {
		case 0:
			in, ok := e.control(h[40:48], data)
			if !ok {
				be.PutUint32(r[20:], 0xffffffff-uint32(syscall.EPIPE)+1)
			}
			n := len(in)
			if dir == 0 {
				n = length
			}
			finish(in, n, 0)
		case 7: // the interrupt endpoint reports nothing, as polling must do
		default:
			mu.Lock()
			start := next[ep]
			if now := time.Now(); start.Before(now) {
				start = now
			}
			next[ep] = start.Add(time.Duration(packets) * time.Millisecond)
			end := next[ep]
			mu.Unlock()
			in, total := e.audio(dir, data, iso)
			finish(in, total, time.Until(end))
		}
	}
}

// audio handles one packet of sound per millisecond.
func (e *emulator) audio(dir uint32, data, iso []byte) (in []byte, total int) {
	be := binary.BigEndian
	e.mu.Lock()
	defer e.mu.Unlock()
	for p := range len(iso) / 16 {
		d := iso[16*p:]
		offset, size := int(be.Uint32(d)), int(be.Uint32(d[4:]))
		if dir == 0 {
			e.playedAt = time.Now()
			for i := offset; i+4 <= offset+size; i += 4 {
				e.played = append(e.played, int16(binary.LittleEndian.Uint16(data[i:]))) //nolint:gosec // test data
				e.right = e.right || data[i+2] != 0 || data[i+3] != 0
			}
		} else {
			size = 96
			for range 48 {
				in = binary.LittleEndian.AppendUint16(in, uint16(e.capture(e.n))) //nolint:gosec // test data
				e.n++
			}
		}
		be.PutUint32(d[8:], uint32(size))
		be.PutUint32(d[12:], 0)
		total += size
	}
	return in, total
}

// control answers requests to endpoint 0.
func (e *emulator) control(setup, data []byte) (in []byte, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	kind, req := setup[0], setup[1]
	value, index, length := binary.LittleEndian.Uint16(setup[2:]), binary.LittleEndian.Uint16(setup[4:]), int(binary.LittleEndian.Uint16(setup[6:]))
	device, config := descriptors()
	switch {
	case req == 6 && kind == 0x80 && value>>8 == 1:
		in = device
	case req == 6 && kind == 0x80 && value>>8 == 2:
		in = config
	case req == 6 && kind == 0x80 && value>>8 == 3:
		text := map[byte]string{1: "C-Media Electronics Inc.", 2: "USB PnP Sound Device"}[byte(value)] //nolint:gosec // test data
		in = []byte{4, 3, 9, 4}
		if value&0xff != 0 {
			in = []byte{byte(2 + 2*len(text)), 3} //nolint:gosec // test data
			for _, c := range text {
				in = append(in, byte(c), 0) //nolint:gosec // test data
			}
		}
	case req == 6 && kind == 0x81:
		in = hidReport
	case kind == 0xa1 && index == 3 && req == 1: // read the inputs
		in = []byte{e.in, 0, 0, 0}
	case kind == 0x21 && index == 3 && req == 9: // set the outputs
		copy(e.out[:], data)
		e.writes++
	case kind == 0xa1 && index&0xff == 0: // read a mixer setting
		key := index | value>>8
		cur := e.controls[key]
		if cur == nil {
			cur = make([]byte, length)
		}
		in = map[byte][]byte{0x81: cur, 0x82: {0, 0xdb}, 0x83: {0, 0}, 0x84: {0, 1}}[req]
	case kind == 0x21 && index&0xff == 0:
		e.controls[index|value>>8] = data
	case kind&0x80 == 0: // configuration, interface, sample rate
	case kind&0x7f <= 2:
		in = make([]byte, length)
	default:
		return nil, false
	}
	return in[:min(len(in), length)], true
}

// newEmulator plugs in a card, or skips the test on a computer without the
// virtual USB hub. deploy/node/test-usb.sh runs these tests in a virtual
// computer that has it.
func newEmulator(t *testing.T, port int) (*emulator, string) {
	t.Helper()
	if os.Getenv("LFM_TEST_USB") == "" {
		t.Skip("needs the virtual USB hub; run deploy/node/test-usb.sh")
	}
	e, err := attach(port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { detach(port); time.Sleep(300 * time.Millisecond) })
	var id string
	eventually(t, "Linux finds the card", func() bool {
		for _, f := range Scan("/sys") {
			if strings.HasSuffix(f.ID, fmt.Sprintf("-%d", port+1)) && f.Problem == "" {
				if _, err := os.Stat(filepath.Join("/dev", f.Hidraw)); err == nil {
					id = f.ID
				}
			}
		}
		return id != ""
	})
	time.Sleep(200 * time.Millisecond) // the device files follow
	return e, id
}
