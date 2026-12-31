// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package radio defines the driver interface that every radio interface card
// implements. The rest of the system never needs to know which card is in use.
package radio

import (
	"errors"
	"time"
)

// Audio crosses the driver interface as 20 ms frames of 48 kHz mono samples.
const (
	SampleRate    = 48000
	FrameDuration = 20 * time.Millisecond
	FrameSamples  = SampleRate / 50
)

// Frame is one 20 ms block of audio.
type Frame [FrameSamples]int16

// ErrDeviceLost is returned while the interface card is not available.
var ErrDeviceLost = errors.New("radio interface card is not available")

// ErrChanging is returned while the radio is still changing channel. It must
// not be keyed yet, or it might transmit on the wrong one.
var ErrChanging = errors.New("the radio is changing channel")

// Capabilities says what a card and its profile can do.
type Capabilities struct {
	Driver          string `json:"driver"`
	FullDuplex      bool   `json:"fullDuplex"`
	COS             bool   `json:"cos"`
	CTCSS           bool   `json:"ctcss"`
	Channels        int    `json:"channels"`
	ChannelReadback bool   `json:"channelReadback"`
}

// EventKind says what changed.
type EventKind int

// The kinds of event a driver reports.
const (
	// EventCOS reports the squelch opening (On) or closing.
	EventCOS EventKind = iota
	// EventCTCSS reports the CTCSS decoder detecting a tone (On) or losing it.
	EventCTCSS
	// EventDevice reports the card becoming available (On) or disappearing.
	EventDevice
)

// Event is a change that the card noticed.
type Event struct {
	Kind EventKind
	On   bool
	At   time.Time
}

// Port is one radio connected through an interface card. A card with two radio
// ports appears as two Ports. Methods are safe for concurrent use.
//
// The node core owns the transmit rules: heartbeats and the time-out timer. A
// driver must in addition release PTT when it is closed, and should arrange for
// the hardware to release PTT if the whole program stops.
type Port interface {
	Capabilities() Capabilities

	// Receive delivers audio from the radio as a continuous stream, also while
	// the squelch is closed. Frames are dropped if the reader falls behind.
	Receive() <-chan Frame
	// Events delivers squelch and device changes in order.
	Events() <-chan Event

	// Transmit queues audio for the radio. It does not key the transmitter.
	Transmit(Frame) error
	// SetPTT keys or releases the transmitter.
	SetPTT(on bool) error
	// PTT reports the actual state of the PTT line.
	PTT() bool

	// SetChannel selects channel 1..Capabilities().Channels. It fails while the
	// radio transmits.
	SetChannel(n int) error
	// Channel returns the channel the radio is on, as far as the card knows.
	Channel() int

	// Close releases PTT and frees the card.
	Close() error
}

// Reporter is a Port that can describe its card, for finding faults. A report
// must not hold anything private.
type Reporter interface {
	Report() []string
}
