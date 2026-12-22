//go:build linux && (amd64 || arm64)

// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// This file talks to Linux directly, so that the program needs no C library.
// The numbers and layouts are the kernel's interface for 64-bit programs, from
// sound/asound.h and linux/hidraw.h. They never change.
const (
	pcmHWParams = 0xc2604111
	pcmSWParams = 0xc0884113
	pcmPrepare  = 0x4140
	pcmStart    = 0x4142
	pcmDrop     = 0x4143
	pcmWrite    = 0x40184150
	pcmRead     = 0x80184151

	ctlList  = 0xc0505510
	ctlInfo  = 0xc1105511
	ctlWrite = 0xc4c85513

	hidGetInput = 0xc005480a // a report of 4 bytes, after its number

	// The buffer is 4 periods of one frame. Playing starts when 3 are full.
	periods = 4

	// maxXruns is how many times in a row a stream may run dry.
	maxXruns = 5
)

var native = binary.NativeEndian

// New runs the radio behind the card named in the settings. sys and dev are
// normally /sys and /dev.
func New(sys, dev string, p radio.Profile, set radio.Settings, log *slog.Logger) *Port {
	return newPort(p, set, func() (hardware, error) {
		f, err := find(sys, set.Card)
		if err != nil {
			return nil, err
		}
		return openCard(dev, f, p, set)
	}, log)
}

func find(sys, id string) (Found, error) {
	all := Scan(sys)
	i := slices.IndexFunc(all, func(f Found) bool { return f.ID == id })
	if i < 0 {
		return Found{}, errors.New("the card is not connected")
	}
	if all[i].Problem != "" {
		return Found{}, errors.New(all[i].Problem)
	}
	return all[i], nil
}

// Release releases PTT on a card without using it for anything else.
func Release(sys, dev, card string, p radio.Profile) error {
	f, err := find(sys, card)
	if err != nil {
		return err
	}
	h, err := openHID(dev, f)
	if err != nil {
		return err
	}
	defer h.close()
	return h.set(0, p.PTT)
}

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	for {
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg))
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return errno
		}
		return nil
	}
}

type hid struct {
	mu   sync.Mutex
	fd   int
	bits byte
	mask byte
}

func openHID(dev string, f Found) (*hid, error) {
	fd, err := syscall.Open(dev+"/"+f.Hidraw, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("opening the card's control lines: %w", err)
	}
	return &hid{fd: fd}, nil
}

func (h *hid) close() { _ = syscall.Close(h.fd) }

func (h *hid) set(bits, mask byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bits, h.mask = h.bits&^mask|bits&mask, h.mask|mask
	// Report number 0, then: ordinary outputs, their values, which lines are
	// outputs, and nothing for the digital sound output.
	report := []byte{0, 0, h.bits, h.mask, 0}
	for {
		n, err := syscall.Write(h.fd, report)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err == nil && n != len(report) {
			err = errors.New("short write")
		}
		return err
	}
}

func (h *hid) inputs() (byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var report [5]byte
	if err := ioctl(h.fd, hidGetInput, unsafe.Pointer(&report)); err != nil { //nolint:gosec // an array of the right size
		return 0, err
	}
	return report[1], nil
}

// card is an open C-Media card.
type card struct {
	hid      *hid
	in, out  *stream
	info     []string
	stopping atomic.Bool
}

// openCard starts with releasing PTT, before anything else can fail.
func openCard(dev string, f Found, p radio.Profile, set radio.Settings) (hw hardware, err error) {
	h, err := openHID(dev, f)
	if err != nil {
		return nil, err
	}
	c := &card{hid: h, info: []string{"USB: " + f.Name}}
	defer func() {
		if err != nil {
			c.Close()
		}
	}()
	if err := h.set(0, p.PTT); err != nil {
		return nil, fmt.Errorf("releasing PTT: %w", err)
	}
	if err := c.setLevels(fmt.Sprintf("%s/snd/controlC%d", dev, f.Sound), set); err != nil {
		return nil, fmt.Errorf("setting the levels: %w", err)
	}
	if c.out, err = openStream(fmt.Sprintf("%s/snd/pcmC%dD0p", dev, f.Sound), true); err != nil {
		return nil, fmt.Errorf("opening the audio output: %w", err)
	}
	if c.in, err = openStream(fmt.Sprintf("%s/snd/pcmC%dD0c", dev, f.Sound), false); err != nil {
		return nil, fmt.Errorf("opening the audio input: %w", err)
	}
	c.info = append(c.info, fmt.Sprintf("audio channels: %d in, %d out", c.in.channels, c.out.channels))
	return c, nil
}

func (c *card) SetOutputs(bits, mask byte) error { return c.hid.set(bits, mask) }
func (c *card) Inputs() (byte, error)            { return c.hid.inputs() }

func (c *card) Describe() []string {
	return append(slices.Clone(c.info), fmt.Sprintf("audio was late %d times in, %d times out", c.in.late.Load(), c.out.late.Load()))
}

func (c *card) Capture(f *radio.Frame) error {
	if err := c.in.transfer(&c.stopping); err != nil {
		return err
	}
	for i := range f {
		f[i] = c.in.buf[i*c.in.channels]
	}
	return nil
}

// Play sends the frame on the left channel, which these cards use for voice.
// The right one, meant for a separate tone, stays silent.
func (c *card) Play(f *radio.Frame) error {
	for i, v := range f {
		c.out.buf[i*c.out.channels] = v
	}
	return c.out.transfer(&c.stopping)
}

func (c *card) Stop() {
	c.stopping.Store(true)
	for _, s := range []*stream{c.in, c.out} {
		_ = ioctl(s.fd, pcmDrop, nil)
	}
}

func (c *card) Close() {
	for _, s := range []*stream{c.in, c.out} {
		if s != nil {
			_ = syscall.Close(s.fd)
		}
	}
	c.hid.close()
}

// stream is audio in one direction. The kernel stops it when the program does
// not keep up. That is wanted: a hanging program must not keep a card alive.
type stream struct {
	fd       int
	play     bool
	channels int
	buf      []int16
	xruns    int
	late     atomic.Int64
}

func openStream(path string, play bool) (*stream, error) {
	// Without O_NONBLOCK, opening a card that is in use would wait forever.
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	s := &stream{fd: fd, play: play}
	if err := s.setup(); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	return s, nil
}

func (s *stream) setup() error {
	if err := syscall.SetNonblock(s.fd, false); err != nil {
		return err
	}
	// The chip plays in stereo and records in mono. Others may differ.
	order := []int{1, 2}
	if s.play {
		order = []int{2, 1}
	}
	var err error
	for _, n := range order {
		if err = s.params(n); err == nil {
			s.channels = n
			break
		}
	}
	if err != nil {
		return fmt.Errorf("48 kHz audio: %w", err)
	}
	s.buf = make([]int16, radio.FrameSamples*s.channels)
	return s.start()
}

func (s *stream) params(channels int) error {
	const (
		masks, intervals = 4, 0x104
		access, format   = 0, 1
		firstInterval    = 8
		nChannels, rate  = 10, 11
		periodSize       = 13
		nPeriods         = 15
		integer          = 1 << 2
	)
	hw := make([]byte, 0x260)
	for i := masks; i < masks+3*32; i++ {
		hw[i] = 0xff
	}
	for i := range 12 {
		native.PutUint32(hw[intervals+12*i+4:], ^uint32(0)) // from 0 to the largest
	}
	mask := func(p, bit int) {
		clear(hw[masks+32*p : masks+32*(p+1)])
		hw[masks+32*p+bit/8] = 1 << (bit % 8)
	}
	value := func(p, v int) {
		b := hw[intervals+12*(p-firstInterval):]
		native.PutUint32(b, uint32(v))     //nolint:gosec // small constants
		native.PutUint32(b[4:], uint32(v)) //nolint:gosec // small constants
		native.PutUint32(b[8:], integer)
	}
	mask(access, 3) // whole frames, read or written in one call
	mask(format, 2) // 16-bit samples, lowest byte first
	value(nChannels, channels)
	value(rate, radio.SampleRate)
	value(periodSize, radio.FrameSamples)
	value(nPeriods, periods)
	native.PutUint32(hw[0x200:], ^uint32(0))                                 // all of them are requested
	if err := ioctl(s.fd, pcmHWParams, unsafe.Pointer(&hw[0])); err != nil { //nolint:gosec // 608 bytes, as the kernel expects
		return err
	}

	const buffer = radio.FrameSamples * periods
	sw := make([]byte, 0x88)
	native.PutUint32(sw[4:], 1)
	native.PutUint64(sw[0x10:], radio.FrameSamples) // wake up for each frame
	native.PutUint64(sw[0x18:], 1)
	start := uint64(1)
	if s.play {
		start = radio.FrameSamples * (periods - 1)
	}
	native.PutUint64(sw[0x20:], start)
	native.PutUint64(sw[0x28:], buffer)                     // stop when the buffer has run dry or over
	return ioctl(s.fd, pcmSWParams, unsafe.Pointer(&sw[0])) //nolint:gosec // 136 bytes, as the kernel expects
}

func (s *stream) start() error {
	if err := ioctl(s.fd, pcmPrepare, nil); err != nil {
		return err
	}
	if s.play {
		return nil // starts when the buffer is almost full
	}
	return ioctl(s.fd, pcmStart, nil)
}

// transfer reads or writes one whole frame.
func (s *stream) transfer(stopping *atomic.Bool) error {
	req := uintptr(pcmRead)
	if s.play {
		req = pcmWrite
	}
	for done := 0; done < radio.FrameSamples; {
		if stopping.Load() {
			return errors.New("stopped")
		}
		x := struct {
			result int64
			buf    unsafe.Pointer
			frames uint64
		}{buf: unsafe.Pointer(&s.buf[done*s.channels]), frames: uint64(radio.FrameSamples - done)} //nolint:gosec // done is at most a frame
		err := ioctl(s.fd, req, unsafe.Pointer(&x)) //nolint:gosec // see the type of x
		runtime.KeepAlive(s.buf)
		if errors.Is(err, syscall.EPIPE) && s.xruns < maxXruns {
			// Audio was late once. Start again with an empty buffer.
			s.xruns++
			s.late.Add(1)
			done = 0
			if err := s.start(); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		done += int(x.result)
	}
	s.xruns = 0
	return nil
}

// control is one of the card's own settings, such as a level.
type control struct {
	name     string
	id       [64]byte
	kind     uint32
	count    int
	min, max int64
}

// setLevels sets the card's own mixer.
func (c *card) setLevels(path string, set radio.Settings) error {
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer func() { _ = syscall.Close(fd) }()
	controls, err := listControls(fd)
	if err != nil {
		return err
	}
	onOff := func(on bool) int64 {
		if on {
			return 1
		}
		return 0
	}
	percent := func(x control, p int) int64 { return x.min + (x.max-x.min)*int64(p)/100 }
	seen := map[string]bool{}
	for _, x := range controls {
		var v []int64
		switch x.name {
		case "Mic Playback Switch", "Mic Playback Volume":
			// This path plays what the radio receives straight back into its
			// transmitter. It must be off.
			v = []int64{x.min}
		case "Mic Capture Switch":
			v = []int64{1}
		case "Mic Capture Volume":
			v = []int64{percent(x, set.RXLevel)}
		case "Auto Gain Control":
			v = []int64{onOff(set.RXBoost)} // on these chips, a fixed boost
		case "Speaker Playback Switch":
			v = []int64{1}
		case "Speaker Playback Volume":
			v = []int64{percent(x, set.TXLevel), x.min}
		default:
			c.info = append(c.info, fmt.Sprintf("mixer: %q, %d values, %d to %d, not used", x.name, x.count, x.min, x.max))
			continue
		}
		if err := x.write(fd, v); err != nil {
			return fmt.Errorf("%s: %w", x.name, err)
		}
		seen[x.name] = true
		c.info = append(c.info, fmt.Sprintf("mixer: %q, %d values, %d to %d, set to %v", x.name, x.count, x.min, x.max, v))
	}
	for _, name := range []string{"Speaker Playback Volume", "Mic Capture Volume"} {
		if !seen[name] {
			c.info = append(c.info, "mixer: there is no "+name+", so its level cannot be set")
		}
	}
	return nil
}

func listControls(fd int) ([]control, error) {
	const space = 64
	ids := make([][64]byte, space)
	var list struct {
		offset, space, used, count uint32
		pids                       unsafe.Pointer
		_                          [56]byte
	}
	list.space, list.pids = space, unsafe.Pointer(&ids[0]) //nolint:gosec // space is its length
	err := ioctl(fd, ctlList, unsafe.Pointer(&list))       //nolint:gosec // see the type of list
	runtime.KeepAlive(ids)
	if err != nil {
		return nil, err
	}
	var all []control
	for _, id := range ids[:list.used] {
		info := make([]byte, 0x110)
		copy(info, id[:])
		if err := ioctl(fd, ctlInfo, unsafe.Pointer(&info[0])); err != nil { //nolint:gosec // an array of the right size
			return nil, err
		}
		name, _, _ := strings.Cut(string(id[16:60]), "\x00")
		x := control{name: name, id: id, kind: native.Uint32(info[64:]), count: int(native.Uint32(info[72:])), max: 1}
		if x.kind == 2 { // a number, not a switch
			x.min, x.max = int64(native.Uint64(info[0x50:])), int64(native.Uint64(info[0x58:])) //nolint:gosec // signed in the kernel too
		}
		all = append(all, x)
	}
	return all, nil
}

// write sets the values. The last one is repeated if the control has more.
func (x control) write(fd int, values []int64) error {
	b := make([]byte, 0x4c8)
	copy(b, x.id[:])
	for i := range x.count {
		v := values[min(i, len(values)-1)]
		native.PutUint64(b[0x48+8*i:], uint64(v)) //nolint:gosec // signed in the kernel too
	}
	return ioctl(fd, ctlWrite, unsafe.Pointer(&b[0])) //nolint:gosec // an array of the right size
}
