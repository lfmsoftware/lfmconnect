// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package radio

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Details describe the radio behind an interface card: its type, how it can
// change channel and what its channels are. They record how the radio itself
// has been programmed. Writing them here does not program the radio.
type Details struct {
	// Model is the type of the radio, such as "Motorola CM360".
	Model string `json:"model,omitempty"`
	// ChannelChange is one of the ChannelChanges, or empty if not known. It says
	// what the radio could do. What works now depends on the interface card.
	ChannelChange string    `json:"channelChange,omitempty"`
	Channels      []Channel `json:"channels,omitempty"`
	// Current is the number of the channel that somebody has set on the radio
	// by hand. It counts only while the card cannot change channel. 0 means not
	// known.
	Current int `json:"current,omitempty"`
}

// Channel is one channel as it is programmed in the radio.
type Channel struct {
	// Number is the channel's place in the radio, counted from 1. A card that
	// can change channel selects it by this number.
	Number int `json:"number"`
	// Name is the channel's official name, such as "RHA CH12".
	Name string `json:"name"`
	// Tactical is what the channel is called on this radio for now, such as
	// "SAR OPS 1". It may be empty.
	Tactical string `json:"tacticalName,omitempty"`
	// RX and TX are the frequencies in hertz. TX is 0 on a channel that is
	// only for listening, and the radio then never transmits.
	RX int64 `json:"rx"`
	TX int64 `json:"tx,omitempty"`
	// RXTone and TXTone are CTCSS tones in tenths of a hertz. 0 means none.
	RXTone     int    `json:"rxTone,omitempty"`
	TXTone     int    `json:"txTone,omitempty"`
	Modulation string `json:"modulation"`
	// Power is the transmit power in milliwatts. 0 means not known.
	Power int `json:"power,omitempty"`
}

// Option is one choice, with its name for people.
type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Tones says whether a kind of modulation can have CTCSS tones.
	Tones bool `json:"tones,omitempty"`
}

// ChannelChanges lists the ways to change a radio's channel.
var ChannelChanges = []Option{
	{ID: "hand", Name: "Only by hand on the radio"},
	{ID: "lines", Name: "Channel lines of the accessory connector"},
	{ID: "data", Name: "Commands over a data connection, such as a serial port"},
}

// Modulations lists the kinds of modulation.
var Modulations = []Option{
	{ID: "fm-25", Name: "FM, 25 kHz", Tones: true},
	{ID: "fm-12.5", Name: "FM, 12.5 kHz", Tones: true},
	{ID: "am", Name: "AM"},
	{ID: "dmr", Name: "DMR"},
	{ID: "c4fm", Name: "C4FM"},
	{ID: "dstar", Name: "D-STAR"},
	{ID: "other", Name: "Other"},
}

// Tones lists the CTCSS tones in use, in tenths of a hertz.
var Tones = []int{
	670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273,
	1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966,
	1995, 2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541,
}

// Limits of what can be written down. MaxChannels keeps a radio's details well
// inside one web request.
const (
	MaxChannels      = 128
	maxChannelNumber = 9999
	maxText          = 40
	minFrequency     = 100_000
	maxFrequency     = 6_000_000_000
	maxPower         = 1_000_000
)

// Channel returns the channel with a number.
func (d Details) Channel(number int) (Channel, bool) {
	i := slices.IndexFunc(d.Channels, func(c Channel) bool { return c.Number == number })
	if i < 0 {
		return Channel{}, false
	}
	return d.Channels[i], true
}

// Validate reports why the details cannot be saved.
func (d Details) Validate() error {
	switch {
	case utf8.RuneCountInString(d.Model) > maxText:
		return fmt.Errorf("the type of the radio can have %d characters", maxText)
	case d.ChannelChange != "" && !has(ChannelChanges, d.ChannelChange):
		return errors.New("unknown way to change channel")
	case len(d.Channels) > MaxChannels:
		return fmt.Errorf("a radio can have %d channels here", MaxChannels)
	}
	seen := map[int]bool{}
	for _, c := range d.Channels {
		if err := c.validate(); err != nil {
			return fmt.Errorf("channel %d: %w", c.Number, err)
		}
		if seen[c.Number] {
			return fmt.Errorf("two channels have the number %d", c.Number)
		}
		seen[c.Number] = true
	}
	if d.Current != 0 && !seen[d.Current] {
		return errors.New("the channel in use now is not in the list")
	}
	return nil
}

func (c Channel) validate() error {
	inRange := func(hz int64) bool { return hz >= minFrequency && hz <= maxFrequency }
	i := slices.IndexFunc(Modulations, func(o Option) bool { return o.ID == c.Modulation })
	switch {
	case c.Number < 1 || c.Number > maxChannelNumber:
		return fmt.Errorf("the number must be from 1 to %d", maxChannelNumber)
	case strings.TrimSpace(c.Name) == "" || utf8.RuneCountInString(c.Name) > maxText:
		return fmt.Errorf("give an official name of up to %d characters", maxText)
	case utf8.RuneCountInString(c.Tactical) > maxText:
		return fmt.Errorf("a tactical name can have %d characters", maxText)
	case !inRange(c.RX) || c.TX != 0 && !inRange(c.TX):
		return errors.New("a frequency must be from 0.1 to 6000 MHz")
	case i < 0:
		return errors.New("choose a modulation")
	case c.RXTone != 0 && !slices.Contains(Tones, c.RXTone) || c.TXTone != 0 && !slices.Contains(Tones, c.TXTone):
		return errors.New("unknown CTCSS tone")
	case (c.RXTone != 0 || c.TXTone != 0) && !Modulations[i].Tones:
		return errors.New("only FM can have CTCSS tones")
	case c.TX == 0 && (c.TXTone != 0 || c.Power != 0):
		return errors.New("a channel that is only for listening has no transmit tone or power")
	case c.Power < 0 || c.Power > maxPower:
		return errors.New("the power must be from 0 to 1000 W")
	}
	return nil
}

func has(list []Option, id string) bool {
	return slices.ContainsFunc(list, func(o Option) bool { return o.ID == id })
}

// PlanChannel is a channel of a published channel plan, to save typing.
type PlanChannel struct {
	Number    int    `json:"number"`
	Frequency int64  `json:"frequency"`
	Use       string `json:"use"`
	// MaxERP is the highest effective radiated power of a mobile station, in
	// watts. It is not the power of the radio, which depends on the antenna too.
	MaxERP int `json:"maxErp"`
}

const (
	useRescue  = "voluntary rescue"
	useRacing  = "car racing"
	useRoad    = "road services"
	useGeneral = "recreational and professional"
)

// RHA68Plan lists the RHA68 channels. All are FM, 25 kHz, with the same
// frequency in both directions. Conditions apply, for example near a border.
//
// Source: Traficom, Regulation 15 AW/2026 M, section 11.3, in force since 31
// March 2026, https://www.traficom.fi/sites/default/files/media/file/Regulation%2015AW2026M.pdf
var RHA68Plan = []PlanChannel{
	{1, 68_100_000, useRoad, 25},
	{2, 68_300_000, useRacing, 25},
	{3, 68_425_000, useRescue, 25},
	{4, 68_525_000, useRacing, 25},
	{5, 68_050_000, useGeneral, 5},
	{6, 68_575_000, useGeneral, 5},
	{7, 68_175_000, useGeneral, 5},
	{8, 67_500_000, useGeneral, 5},
	{9, 71_375_000, useGeneral, 5},
	{10, 71_425_000, useGeneral, 5},
	{11, 71_475_000, useGeneral, 5},
	{12, 71_625_000, useGeneral, 5},
	{13, 70_200_000, useGeneral, 5},
	{14, 71_025_000, useGeneral, 5},
	{15, 71_050_000, useGeneral, 25},
	{16, 71_100_000, useGeneral, 25},
	{17, 68_225_000, useRescue, 25},
	{18, 68_375_000, useGeneral, 25},
	{19, 71_175_000, useGeneral, 25},
	{20, 71_750_000, useGeneral, 25},
	{21, 71_900_000, useGeneral, 25},
	{22, 71_350_000, useGeneral, 5},
	{23, 71_550_000, useGeneral, 5},
	{24, 71_575_000, useGeneral, 5},
	{25, 71_600_000, useGeneral, 5},
	{26, 72_325_000, useGeneral, 5},
}
