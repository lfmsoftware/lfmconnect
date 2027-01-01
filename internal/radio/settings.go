// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package radio

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ProfileSimulated is the profile of the card made of software.
const ProfileSimulated = "simulated"

// CardSimulated is the identity of the card made of software.
const CardSimulated = "simulated"

// Profile describes one model of interface card. The driver for its family
// does the work, so a similar card needs only a new profile.
type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Driver names the family of cards.
	Driver string `json:"-"`
	// PTT is the bit of the output that keys the radio when it is 1.
	PTT byte `json:"-"`
	// COS and CTCSS are the input lines, as bits of the first input byte. A
	// bit is 1 while the radio holds the line low. Zero means no such line.
	COS   byte `json:"-"`
	CTCSS byte `json:"-"`
	// Channels is how many channels the card can select. 1 means that the
	// radio stays on the channel it is set to.
	Channels int `json:"-"`
	// Steering holds the output bits that select each channel, starting with
	// channel 1. It is nil for a card without channel lines.
	Steering   []byte `json:"-"`
	FullDuplex bool   `json:"-"`
	// Tested says whether the profile has been tried with a real card.
	Tested bool `json:"tested"`
}

// DriverCMedia is the driver for USB cards with a C-Media CM108 or CM119 chip.
const DriverCMedia = "cmedia"

// Input lines of the C-Media chips. They are the volume keys of a headset.
const (
	lineVolumeUp   = 0x01
	lineVolumeDown = 0x02
)

// Output lines of the C-Media chips. Only the CM119 has GPIO 5 to 8.
const (
	gpio3 = 1 << 2
	gpio6 = 1 << 5
	gpio7 = 1 << 6
)

// maxtracSteering is for a radio with Channel Select 1 on pin 8 and Channel
// Select 2 on pin 14 of its accessory connector, both active low. The card
// pulls pin 8 low with GPIO 6 and pin 14 with GPIO 7. The lines make a binary
// number, which is the channel. With no line low, a Motorola GM300 stays on the
// channel chosen on its front panel. That must be channel 4.
var maxtracSteering = []byte{gpio6, gpio7, gpio6 | gpio7, 0}

// Profiles lists every card that can be used.
var Profiles = []Profile{
	{
		ID: "rim-lite", Name: "Repeater Builder RIM-Lite", Driver: DriverCMedia,
		PTT: gpio3, COS: lineVolumeDown, CTCSS: lineVolumeUp, Channels: 1, FullDuplex: true,
	},
	{
		// Pin 8 selects the channel here, so the card's CTCSS input, on the same
		// pin, cannot be used.
		ID: "rim-maxtrac", Name: "Repeater Builder RIM-Maxtrac", Driver: DriverCMedia,
		PTT: gpio3, COS: lineVolumeDown, Channels: len(maxtracSteering), Steering: maxtracSteering, FullDuplex: true,
	},
	{
		ID: "cm119-allstar", Name: "Other CM108/CM119 card with the usual AllStarLink wiring", Driver: DriverCMedia,
		PTT: gpio3, COS: lineVolumeDown, CTCSS: lineVolumeUp, Channels: 1, FullDuplex: true,
	},
	{ID: ProfileSimulated, Name: "Simulated radio, for testing", Driver: ProfileSimulated, Channels: 7, Tested: true},
}

// FindProfile finds a profile by its ID.
func FindProfile(id string) (Profile, bool) {
	i := slices.IndexFunc(Profiles, func(p Profile) bool { return p.ID == id })
	if i < 0 {
		return Profile{}, false
	}
	return Profiles[i], true
}

// Settings say which card a radio uses and how it is adjusted.
type Settings struct {
	// Card is the card's identity, as the node found it.
	Card    string `json:"card"`
	Profile string `json:"profile"`
	// RXLevel and TXLevel are the card's own level controls, 0 to 100.
	RXLevel int `json:"rxLevel"`
	TXLevel int `json:"txLevel"`
	// RXBoost turns on the extra amplifier of a weak receive signal.
	RXBoost bool `json:"rxBoost,omitempty"`
	// SquelchHigh is for a radio whose squelch line goes high, not low, while
	// it receives.
	SquelchHigh bool `json:"squelchHigh,omitempty"`
	// Duplex says that the radio itself can receive while it transmits, like
	// a repeater.
	Duplex bool `json:"duplex,omitempty"`
}

// Validate reports why the settings cannot be used. Invalid settings must
// never lead to a radio that can transmit.
func (s Settings) Validate() error {
	p, ok := FindProfile(s.Profile)
	switch {
	case !ok:
		return fmt.Errorf("unknown kind of radio interface: %q", s.Profile)
	case strings.TrimSpace(s.Card) == "" || len(s.Card) > 300:
		return errors.New("choose an interface card")
	case (s.Card == CardSimulated) != (p.Driver == ProfileSimulated):
		return errors.New("the card and its kind do not belong together")
	case s.RXLevel < 0 || s.RXLevel > 100 || s.TXLevel < 0 || s.TXLevel > 100:
		return errors.New("a level must be from 0 to 100")
	case s.Duplex && !p.FullDuplex:
		return errors.New("this kind of interface cannot receive while it transmits")
	}
	return nil
}

// Card is an interface card that a node has found.
type Card struct {
	// ID stays the same after a restart. A card with a serial number keeps it
	// in any USB port; another card is known by the port it is in.
	ID   string `json:"id"`
	Name string `json:"name"`
	// ByPort says that the ID belongs to the USB port, not to the card.
	ByPort bool `json:"byPort,omitempty"`
	// Problem says why the card cannot be used. It is empty for a usable one.
	Problem string `json:"problem,omitempty"`
}
