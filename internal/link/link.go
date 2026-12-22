// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package link holds the messages that a radio node and a control node send
// each other, and the code that enrols a radio node.
//
// The radio node dials out over TLS with client certificates. Control messages
// are JSON text messages; audio travels in binary messages.
//
// Transmit safety rests on ticks. The radio node numbers a tick every
// BeatInterval, and each Beat from the control node repeats the newest tick it
// has seen. The radio node transmits only while beats name a talk spurt and
// repeat a recent tick. Delayed or replayed traffic therefore cannot key the
// radio, and neither can a link that works in one direction only.
package link

import (
	"encoding/binary"
	"errors"
	"time"

	"github.com/khuopio/lfmconnect/internal/radio"
)

// Timing shared by both ends of a link.
const (
	BeatInterval = 200 * time.Millisecond
	// MaxAge is the oldest tick that still allows transmitting.
	MaxAge = 800 * time.Millisecond
	// DeadAfter is the silence after which a link is closed.
	DeadAfter = 5 * time.Second
	// MaxMessage limits the size of one message.
	MaxMessage = 16 << 10
)

// FromNode is a message from a radio node. Exactly one field is set.
type FromNode struct {
	Hello  *Hello  `json:"hello,omitempty"`
	Tick   uint64  `json:"tick,omitempty"`
	Status *Status `json:"status,omitempty"`
	// Timeout names a talk spurt that the node's time-out timer cut off.
	Timeout uint64 `json:"timeout,omitempty"`
	// Update is sent by nodes that can update themselves, on every change.
	Update *UpdateStatus `json:"update,omitempty"`
}

// Hello introduces a radio node.
type Hello struct {
	Version      string             `json:"version"`
	Capabilities radio.Capabilities `json:"capabilities"`
	// Platform is the kind of image the node was installed from, if any. Only
	// those nodes update themselves.
	Platform string `json:"platform,omitempty"`
}

// Status is the radio's actual state, sent on every change.
type Status struct {
	Receiving    bool `json:"receiving"`
	Transmitting bool `json:"transmitting"`
	DeviceOK     bool `json:"deviceOk"`
	Channel      int  `json:"channel"`
}

// ToNode is a message to a radio node. Exactly one field is set.
type ToNode struct {
	Beat       *Beat `json:"beat,omitempty"`
	SetChannel int   `json:"setChannel,omitempty"`
	// Update offers a newer version.
	Update *UpdateOffer `json:"update,omitempty"`
}

// Beat is the control node's heartbeat.
type Beat struct {
	Tick uint64 `json:"tick"`
	// Spurt is the talk spurt to transmit, or 0 to release PTT.
	Spurt uint64 `json:"spurt"`
}

// EncodeAudio packs an Opus packet with the talk spurt it belongs to. Audio
// from a radio node uses spurt 0.
func EncodeAudio(spurt uint64, opus []byte) []byte {
	b := make([]byte, 8, 8+len(opus))
	binary.BigEndian.PutUint64(b, spurt)
	return append(b, opus...)
}

// DecodeAudio unpacks a message made by EncodeAudio.
func DecodeAudio(b []byte) (spurt uint64, opus []byte, err error) {
	if len(b) <= 8 {
		return 0, nil, errors.New("audio message is too short")
	}
	return binary.BigEndian.Uint64(b), b[8:], nil
}
