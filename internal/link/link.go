// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package link holds the messages that a radio node and a control node send
// each other, and the code that enrols a radio node.
//
// The radio node dials out over TLS with client certificates. Control messages
// are JSON text messages. Audio and heartbeats go over UDP when both ends know
// how and the network lets them through; see Path. Otherwise audio travels in
// binary messages.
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

	"github.com/lfmsoftware/lfmconnect/internal/radio"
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
}

// Hello introduces a radio node.
type Hello struct {
	Version      string             `json:"version"`
	Capabilities radio.Capabilities `json:"capabilities"`
	// MaxTX is the radio's time-out timer in seconds. Older nodes do
	// not tell it.
	MaxTX int `json:"maxTx,omitempty"`
	// UDP is set by nodes that can use Media.
	UDP bool `json:"udp,omitempty"`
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
	// Media lets the node use UDP too.
	Media *Media `json:"media,omitempty"`
}

// Beat is the control node's heartbeat.
type Beat struct {
	Tick uint64 `json:"tick"`
	// Spurt is the talk spurt to transmit, or 0 to release PTT.
	Spurt uint64 `json:"spurt"`
	// N numbers the beats of a connection. Beats come by two ways, and one that
	// was overtaken must not undo a later one. Older control nodes send 0.
	N uint64 `json:"n,omitempty"`
}

// RelaxedInterval is the time between ticks and beats on the WebSocket while
// UDP works and nothing is transmitted.
const RelaxedInterval = time.Second

// NodeSetup tells a node which radios to run, and asks for facts about them.
type NodeSetup struct {
	// Radios replaces the whole list. A radio that is missing from it stops.
	// null leaves the list as it is.
	Radios []RadioSetup `json:"radios"`
	// Watch asks for fresh readings for WatchFor, while somebody looks at them.
	Watch bool `json:"watch,omitempty"`
	// Report asks for a NodeState with a report.
	Report bool `json:"report,omitempty"`
	// Update offers a newer version of the whole node.
	Update *UpdateOffer `json:"update,omitempty"`
	// Controls lists the control nodes of the cluster, the main one first. It
	// goes only to nodes that have said Roams, and replaces the whole list.
	Controls []ControlAddress `json:"controls,omitempty"`
}

// ControlAddress is where a node can find a control node, and the certificate
// authority to know it by.
type ControlAddress struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	CA      []byte `json:"ca"`
}

// RadioSetup is one radio that a node must run.
type RadioSetup struct {
	ID       string         `json:"id"`
	Settings radio.Settings `json:"settings"`
	// TalkLimit is the radio's own talk time limit in seconds, or 0. It can
	// only make the time-out timer shorter.
	TalkLimit int `json:"talkLimit,omitempty"`
}

// NodeState describes a node: what it is, its cards and its radios.
type NodeState struct {
	Version  string       `json:"version"`
	Computer string       `json:"computer"`
	Cards    []radio.Card `json:"cards"`
	Radios   []RadioState `json:"radios"`
	Report   string       `json:"report,omitempty"`
	// Platform is the kind of image the node was installed from, and Update is
	// how its updating goes. Only such nodes update themselves.
	Platform string        `json:"platform,omitempty"`
	Update   *UpdateStatus `json:"update,omitempty"`
	// Roams is set by nodes that can move to another control node by
	// themselves.
	Roams bool `json:"roams,omitempty"`
}

// RadioState holds the readings of one radio on its node.
type RadioState struct {
	ID       string `json:"id"`
	DeviceOK bool   `json:"deviceOk"`
	Squelch  bool   `json:"squelch"`
	// Level and Peak are the received sound in dB below the loudest possible,
	// measured whether or not the squelch is open.
	Level        float64 `json:"level"`
	Peak         float64 `json:"peak"`
	Transmitting bool    `json:"transmitting"`
	Problem      string  `json:"problem,omitempty"`
}

// How often a node sends its NodeState, and for how long after a Watch it sends
// them faster.
const (
	StateInterval = 2 * time.Second
	WatchInterval = 200 * time.Millisecond
	WatchFor      = 5 * time.Second
	// MaxSetup limits the size of one NodeState or NodeSetup.
	MaxSetup = 256 << 10
)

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
	return be64(b), b[8:], nil
}

func be64(b []byte) uint64 { return binary.BigEndian.Uint64(b) }
