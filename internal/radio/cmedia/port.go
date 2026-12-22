// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package cmedia drives USB radio interface cards built on the C-Media CM108
// and CM119 sound chips, such as the Repeater Builder RIM-Lite.
//
// Linux sees such a card as a sound card and a HID device. The sound card
// carries the audio. The HID device has the output that keys the radio and the
// inputs that report its squelch.
//
// The chip keeps its outputs as they are when the program that set them stops.
// Three things therefore release PTT when the program cannot:
//   - systemd runs "lfm-node -release" whenever the program has stopped, and
//     kills it if it hangs;
//   - the playback stream stops by itself when the program no longer feeds it,
//     and a card with a missing pulse detector watches for that;
//   - the computer's own watchdog restarts a computer that hangs.
package cmedia

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

const (
	pollEvery = 40 * time.Millisecond
	// retryEvery is how often a missing card is looked for.
	retryEvery = time.Second
	// pollTries is how many polls in a row may fail before the card counts as
	// lost.
	pollTries = 3
	// queueFrames limits how far the played audio may fall behind.
	queueFrames = 12
	// leadFrames are collected before a transmission is played, so that small
	// delays on the network are not heard.
	leadFrames = 3
)

// hardware is one open card. A write or read of audio blocks until the card is
// ready for it, which sets the pace.
type hardware interface {
	// SetOutputs sets the output lines in mask to the values in bits.
	SetOutputs(bits, mask byte) error
	// Inputs reads the input lines.
	Inputs() (byte, error)
	Capture(*radio.Frame) error
	Play(*radio.Frame) error
	// Stop makes Capture and Play return at once.
	Stop()
	Close()
	// Describe lists what is known about the card, for a report.
	Describe() []string
}

// Port is a radio behind a C-Media card. It looks for the card again whenever
// it is lost.
type Port struct {
	profile radio.Profile
	set     radio.Settings
	open    func() (hardware, error)
	log     *slog.Logger

	rx     chan radio.Frame
	events chan radio.Event
	tx     chan radio.Frame
	done   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once

	mu  sync.Mutex
	hw  hardware
	ptt bool

	// These are for the report. info describes the card when it was lost.
	info    []string
	lastErr string
	inputs  map[byte]int
	opened  int
	keyed   int
	squelch int
}

var _ radio.Port = (*Port)(nil)

func newPort(p radio.Profile, set radio.Settings, open func() (hardware, error), log *slog.Logger) *Port {
	x := &Port{
		profile: p, set: set, open: open, log: log,
		rx:     make(chan radio.Frame, 10),
		events: make(chan radio.Event, 64),
		tx:     make(chan radio.Frame, queueFrames),
		done:   make(chan struct{}),
		inputs: map[byte]int{},
	}
	x.emit(radio.EventDevice, false)
	x.wg.Go(x.run)
	return x
}

func (p *Port) run() {
	for {
		hw, err := p.open()
		if err == nil {
			err = p.serve(hw)
		}
		select {
		case <-p.done:
			return
		default:
		}
		p.mu.Lock()
		if s := err.Error(); s != p.lastErr {
			p.lastErr = s
			p.log.Warn("the radio interface card cannot be used", "error", err)
		}
		p.mu.Unlock()
		select {
		case <-p.done:
			return
		case <-time.After(retryEvery):
		}
	}
}

// serve uses the card until something fails or the port is closed.
func (p *Port) serve(hw hardware) error {
	defer hw.Close()
	if err := hw.SetOutputs(0, p.profile.PTT); err != nil {
		return fmt.Errorf("releasing PTT: %w", err)
	}
	p.mu.Lock()
	p.hw, p.ptt, p.lastErr = hw, false, ""
	p.opened++
	p.mu.Unlock()
	p.emit(radio.EventDevice, true)

	failed := make(chan error, 3)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for _, f := range []func(hardware, <-chan struct{}) error{p.capture, p.play, p.poll} {
		wg.Go(func() { failed <- f(hw, stop) })
	}
	var err error
	select {
	case err = <-failed:
		p.log.Warn("the radio interface card failed", "error", err)
	case <-p.done:
	}
	close(stop)

	p.mu.Lock()
	// If this fails, the card is gone or is opened again soon, and opening
	// starts with releasing PTT.
	for range 3 {
		if hw.SetOutputs(0, p.profile.PTT) == nil {
			break
		}
	}
	p.hw, p.ptt, p.info = nil, false, hw.Describe()
	p.mu.Unlock()
	hw.Stop()
	wg.Wait()
	if p.profile.COS != 0 {
		p.emit(radio.EventCOS, false)
	}
	p.emit(radio.EventDevice, false)
	return err
}

func stopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func (p *Port) capture(hw hardware, stop <-chan struct{}) error {
	for !stopped(stop) {
		var f radio.Frame
		if err := hw.Capture(&f); err != nil {
			return fmt.Errorf("receiving audio: %w", err)
		}
		select {
		case p.rx <- f:
		default:
		}
	}
	return nil
}

// play feeds the card all the time, with silence when there is nothing to say.
func (p *Port) play(hw hardware, stop <-chan struct{}) error {
	playing, waited := false, 0
	for !stopped(stop) {
		var f radio.Frame
		switch {
		case !p.PTT():
			playing, waited = false, 0
			for len(p.tx) > 0 {
				<-p.tx
			}
		case !playing && len(p.tx) > 0:
			waited++
			playing = len(p.tx) >= leadFrames || waited > leadFrames
		}
		if playing {
			select {
			case f = <-p.tx:
			default:
				playing, waited = false, 0
			}
		}
		if err := hw.Play(&f); err != nil {
			return fmt.Errorf("playing audio: %w", err)
		}
	}
	return nil
}

func (p *Port) poll(hw hardware, stop <-chan struct{}) error {
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	var cos, ctcss bool
	failures := 0
	for {
		select {
		case <-stop:
			return nil
		case <-t.C:
		}
		in, err := hw.Inputs()
		if err != nil {
			if failures++; failures >= pollTries {
				return fmt.Errorf("reading the squelch: %w", err)
			}
			continue
		}
		failures = 0
		in &= p.profile.COS | p.profile.CTCSS
		p.mu.Lock()
		p.inputs[in]++
		p.mu.Unlock()
		if on := (in&p.profile.COS != 0) != p.set.SquelchHigh; p.profile.COS != 0 && on != cos {
			cos = on
			p.mu.Lock()
			p.squelch++
			p.mu.Unlock()
			p.emit(radio.EventCOS, on)
		}
		if on := in&p.profile.CTCSS != 0; on != ctcss {
			ctcss = on
			p.emit(radio.EventCTCSS, on)
		}
	}
}

func (p *Port) emit(kind radio.EventKind, on bool) {
	select {
	case p.events <- radio.Event{Kind: kind, On: on, At: time.Now()}:
	default:
	}
}

// Capabilities implements radio.Port.
func (p *Port) Capabilities() radio.Capabilities {
	return radio.Capabilities{
		Driver: p.profile.ID, FullDuplex: p.set.Duplex && p.profile.FullDuplex,
		COS: p.profile.COS != 0, CTCSS: p.profile.CTCSS != 0, Channels: p.profile.Channels,
	}
}

// Receive implements radio.Port.
func (p *Port) Receive() <-chan radio.Frame { return p.rx }

// Events implements radio.Port.
func (p *Port) Events() <-chan radio.Event { return p.events }

// Transmit implements radio.Port.
func (p *Port) Transmit(f radio.Frame) error {
	p.mu.Lock()
	lost := p.hw == nil
	p.mu.Unlock()
	if lost {
		return radio.ErrDeviceLost
	}
	select {
	case p.tx <- f:
	default: // the card is slower than the audio; late audio would be useless
	}
	return nil
}

// SetPTT implements radio.Port.
func (p *Port) SetPTT(on bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.hw == nil {
		return radio.ErrDeviceLost
	}
	if on == p.ptt {
		return nil
	}
	var bits byte
	if on {
		bits = p.profile.PTT
		p.keyed++
	}
	// After a failure nobody knows what the line does. It then counts as
	// keyed, so that the node core keeps trying to release it.
	p.ptt = true
	if err := p.hw.SetOutputs(bits, p.profile.PTT); err != nil {
		return err
	}
	p.ptt = on
	return nil
}

// PTT implements radio.Port.
func (p *Port) PTT() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ptt
}

// SetChannel implements radio.Port. These cards have no channel lines.
func (p *Port) SetChannel(n int) error {
	if n != 1 {
		return errors.New("this radio interface cannot change channel")
	}
	return nil
}

// Channel implements radio.Port.
func (p *Port) Channel() int { return 1 }

// Close implements radio.Port.
func (p *Port) Close() error {
	p.once.Do(func() { close(p.done) })
	p.wg.Wait()
	return nil
}

// Report implements radio.Reporter.
func (p *Port) Report() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	lines := []string{
		fmt.Sprintf("card in use: %v, opened %d times", p.hw != nil, p.opened),
		fmt.Sprintf("keyed %d times, squelch changed %d times", p.keyed, p.squelch),
		fmt.Sprintf("input lines seen, value and count (squelch=%#02x, tone=%#02x): %v", p.profile.COS, p.profile.CTCSS, p.inputs),
	}
	if p.lastErr != "" {
		lines = append(lines, "problem: "+p.lastErr)
	}
	if p.hw != nil {
		return append(lines, p.hw.Describe()...)
	}
	return append(lines, p.info...)
}
