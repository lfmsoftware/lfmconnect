// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package radio

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// SimOptions configures a simulated radio.
type SimOptions struct {
	// Channels is how many channels can be selected. The default is 7.
	Channels int
	// CallEvery makes a simulated field radio call at this interval. Zero
	// turns calls off.
	CallEvery time.Duration
	// CallLength is how long each call lasts. The default is 3 seconds.
	CallLength time.Duration
	// Parrot plays back every transmission as if a field radio answered.
	Parrot bool
}

const (
	parrotDelay = 700 * time.Millisecond
	parrotMax   = 30 * time.Second
)

// Sim is a radio interface card made of software. It needs no hardware, so
// development and automated tests use it.
type Sim struct {
	opts   SimOptions
	rx     chan Frame
	events chan Event
	done   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once

	mu       sync.Mutex
	ptt      bool
	cos      bool
	lost     bool
	stuck    bool
	calling  bool
	channel  int
	phase    float64
	nextCall time.Time
	callEnd  time.Time
	recorded []Frame
	replay   []Frame
	replayAt time.Time
	sent     []Frame
	keyed    int
}

var _ Port = (*Sim)(nil)

// NewSim starts a simulated radio.
func NewSim(opts SimOptions) *Sim {
	if opts.Channels == 0 {
		opts.Channels = 7
	}
	if opts.CallLength == 0 {
		opts.CallLength = 3 * time.Second
	}
	s := &Sim{
		opts:    opts,
		rx:      make(chan Frame, 10),
		events:  make(chan Event, 64),
		done:    make(chan struct{}),
		channel: 1,
	}
	if opts.CallEvery > 0 {
		s.nextCall = time.Now().Add(opts.CallEvery)
	}
	s.wg.Add(1)
	go s.run()
	return s
}

func (s *Sim) run() {
	defer s.wg.Done()
	t := time.NewTicker(FrameDuration)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case now := <-t.C:
			s.step(now)
		}
	}
}

// step produces one frame of received audio and updates the squelch.
func (s *Sim) step(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lost {
		return
	}
	if s.opts.CallEvery > 0 && now.After(s.nextCall) {
		s.callEnd = now.Add(s.opts.CallLength)
		s.nextCall = s.callEnd.Add(s.opts.CallEvery)
	}

	var f Frame
	open := false
	switch {
	case s.ptt:
		// A half-duplex radio hears nothing while it transmits.
	case s.stuck:
		open = true
	case s.calling || now.Before(s.callEnd):
		open = true
		s.tone(&f)
	case len(s.replay) > 0 && now.After(s.replayAt):
		open = true
		f, s.replay = s.replay[0], s.replay[1:]
	}
	s.setCOS(open, now)
	select {
	case s.rx <- f:
	default:
	}
}

// tone fills f with a warbling test signal that is easy to recognise.
func (s *Sim) tone(f *Frame) {
	for i := range f {
		s.phase += 1.0 / SampleRate
		freq := 600.0
		if int(s.phase*4)%2 == 1 {
			freq = 900.0
		}
		f[i] = int16(8000 * math.Sin(2*math.Pi*freq*s.phase))
	}
}

func (s *Sim) setCOS(open bool, now time.Time) {
	if open == s.cos {
		return
	}
	s.cos = open
	s.emit(Event{Kind: EventCOS, On: open, At: now})
}

func (s *Sim) emit(e Event) {
	select {
	case s.events <- e:
	default:
	}
}

// Capabilities implements Port.
func (s *Sim) Capabilities() Capabilities {
	return Capabilities{Driver: "simulated", COS: true, Channels: s.opts.Channels, ChannelReadback: true}
}

// Receive implements Port.
func (s *Sim) Receive() <-chan Frame { return s.rx }

// Events implements Port.
func (s *Sim) Events() <-chan Event { return s.events }

// Transmit implements Port.
func (s *Sim) Transmit(f Frame) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lost {
		return ErrDeviceLost
	}
	if !s.ptt {
		return nil
	}
	if len(s.sent) < int(parrotMax/FrameDuration) {
		s.sent = append(s.sent, f)
	}
	return nil
}

// SetPTT implements Port.
func (s *Sim) SetPTT(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lost {
		return ErrDeviceLost
	}
	if on == s.ptt {
		return nil
	}
	s.ptt = on
	if on {
		s.keyed++
		s.sent, s.replay = nil, nil
		s.setCOS(false, time.Now())
		return nil
	}
	s.recorded = s.sent
	if s.opts.Parrot {
		s.replay = append([]Frame(nil), s.sent...)
		s.replayAt = time.Now().Add(parrotDelay)
	}
	return nil
}

// PTT implements Port.
func (s *Sim) PTT() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ptt
}

// SetChannel implements Port.
func (s *Sim) SetChannel(n int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lost {
		return ErrDeviceLost
	}
	if n < 1 || n > s.opts.Channels {
		return fmt.Errorf("channel %d is outside 1 to %d", n, s.opts.Channels)
	}
	s.channel = n
	return nil
}

// Channel implements Port.
func (s *Sim) Channel() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.channel
}

// Close implements Port.
func (s *Sim) Close() error {
	s.once.Do(func() { close(s.done) })
	s.wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ptt = false
	return nil
}

// Call starts or ends a call from a simulated field radio.
func (s *Sim) Call(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calling = on
}

// StickSquelch injects a squelch that is stuck open.
func (s *Sim) StickSquelch(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stuck = on
}

// LoseDevice injects the card disappearing (true) or coming back (false).
// Losing the card releases PTT.
func (s *Sim) LoseDevice(lost bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lost == lost {
		return
	}
	now := time.Now()
	if lost {
		s.ptt = false
		s.setCOS(false, now)
	}
	s.lost = lost
	s.emit(Event{Kind: EventDevice, On: !lost, At: now})
}

// Transmitted returns the audio of the current or latest transmission, and how
// many times the transmitter has been keyed.
func (s *Sim) Transmitted() (audio []Frame, keyed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src := s.recorded
	if s.ptt {
		src = s.sent
	}
	return append([]Frame(nil), src...), s.keyed
}
