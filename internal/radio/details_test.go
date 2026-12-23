// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package radio

import (
	"strings"
	"testing"
)

func TestDetailsAreChecked(t *testing.T) {
	good := func() Details {
		return Details{Model: "Motorola CM360", ChannelChange: "lines", Current: 2, Channels: []Channel{
			{Number: 1, Name: "Listen", RX: 68_100_000, Modulation: "fm-25", RXTone: 885},
			{Number: 2, Name: "Pair", RX: 145_600_000, TX: 145_000_000, TXTone: 1188, Modulation: "fm-12.5", Power: 25_000},
			{Number: 3, Name: "Digital", RX: 434_000_000, TX: 434_000_000, Modulation: "dmr"},
		}}
	}
	if err := good().Validate(); err != nil {
		t.Error(err)
	}
	if err := (Details{}).Validate(); err != nil {
		t.Errorf("a radio without details: %v", err)
	}
	for what, spoil := range map[string]func(*Details){
		"an unknown way to change channel": func(d *Details) { d.ChannelChange = "magic" },
		"the same number twice":            func(d *Details) { d.Channels[1].Number = 1 },
		"number 0":                         func(d *Details) { d.Channels[0].Number = 0 },
		"no name":                          func(d *Details) { d.Channels[0].Name = " " },
		"a long tactical name":             func(d *Details) { d.Channels[0].Tactical = strings.Repeat("å", maxText+1) },
		"no receive frequency":             func(d *Details) { d.Channels[0].RX = 0 },
		"MHz instead of Hz":                func(d *Details) { d.Channels[1].TX = 145 },
		"an unknown modulation":            func(d *Details) { d.Channels[0].Modulation = "" },
		"an unknown tone":                  func(d *Details) { d.Channels[1].TXTone = 1000_0 },
		"a tone on a digital channel":      func(d *Details) { d.Channels[2].RXTone = 885 },
		"power without transmitting":       func(d *Details) { d.Channels[0].Power = 5000 },
		"negative power":                   func(d *Details) { d.Channels[1].Power = -1 },
		"a current channel not listed":     func(d *Details) { d.Current = 9 },
		"too many channels":                func(d *Details) { d.Channels = make([]Channel, MaxChannels+1) },
	} {
		d := good()
		if spoil(&d); d.Validate() == nil {
			t.Errorf("accepted %s", what)
		}
	}
}

func TestThePlanMakesValidChannels(t *testing.T) {
	d, used := Details{}, map[int64]bool{}
	for _, p := range RHA68Plan {
		d.Channels = append(d.Channels, Channel{Number: p.Number, Name: p.Use, RX: p.Frequency, TX: p.Frequency, Modulation: "fm-25"})
		if used[p.Frequency] || p.Frequency%25_000 != 0 || p.Frequency < 67_000_000 || p.Frequency > 73_000_000 {
			t.Errorf("channel %d has a wrong frequency", p.Number)
		}
		used[p.Frequency] = true
	}
	if err := d.Validate(); err != nil || len(d.Channels) != 26 {
		t.Errorf("%d channels, %v", len(d.Channels), err)
	}
}
