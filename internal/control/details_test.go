// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

func addRadioManager(t *testing.T, s *Server) {
	t.Helper()
	s.change(t, store.Change{AddUser: &store.User{
		ID: "radios", Name: "R", Email: "r@example.com", Phone: "1", Handle: "radios", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager}},
	}})
}

// details has a normal channel 1 and a channel 2 that is only for listening.
func details(current int) radio.Details {
	return radio.Details{Model: "Example", Current: current, Channels: []radio.Channel{
		{Number: 1, Name: "Rescue", Tactical: " SAR OPS 1 ", RX: 68_425_000, TX: 68_425_000, Modulation: "fm-25"},
		{Number: 2, Name: "Listen", RX: 68_100_000, Modulation: "fm-25"},
	}}
}

func (s *Server) describe(t *testing.T, radioID string, d radio.Details) {
	t.Helper()
	s.change(t, store.Change{SetDetails: &store.Details{Radio: radioID, Details: d}})
}

func TestDispatchersSeeTheChannelInUse(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addRadioManager(t, s)
	anna := dialDispatcher(t, s, "anna")
	startNode(t, s, "r1", time.Minute)
	s.mu.Lock()
	before := s.radios["r1"]
	s.mu.Unlock()

	body, _ := json.Marshal(store.Details{Radio: "r1", Details: details(1)})
	if c, b := adminCall(t, s, "POST", "/api/admin/radios/details", string(body)); c != http.StatusOK {
		t.Fatalf("saving details: %d %s", c, b)
	}
	// The simulated radio has 7 channels and is on channel 1.
	eventually(t, "the channel's name is shown", func() bool {
		r := anna.in("tg").Radios
		return len(r) == 1 && r[0].Current != nil && r[0].Current.Name == "Rescue" && r[0].Current.Tactical == "SAR OPS 1" && len(r[0].List) == 2
	})
	if err := s.setChannel(t.Context(), "boss", "r1", 3); err == nil {
		t.Error("changed to a channel that is not in the list")
	}
	if err := s.setChannel(t.Context(), "boss", "r1", 2); err != nil {
		t.Error(err)
	}
	eventually(t, "the new channel is shown", func() bool {
		c := anna.in("tg").Radios[0].Current
		return c != nil && c.Name == "Listen" && c.TX == 0
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.radios["r1"] != before {
		t.Error("changing the details disconnected the radio")
	}
}

func TestDetailsNeedTheRight(t *testing.T) {
	s, _ := startServer(t)
	s.change(t, store.Change{AddUser: &store.User{
		ID: "radios", Name: "C", Email: "c@example.com", Phone: "1", Handle: "c", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}})
	if c, _ := adminCall(t, s, "POST", "/api/admin/radios/details", `{"radio":"r1","details":{}}`); c != http.StatusForbidden {
		t.Errorf("a user without the right got %d", c)
	}
}

func TestARadioOnAListeningChannelNeverTransmits(t *testing.T) {
	s, _ := startServer(t)
	addRadioManager(t, s)
	sim := startNode(t, s, "r1", time.Minute)
	joinUser(t, s, "u")
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the radio is keyed", sim.PTT)
	d := details(0)
	d.Channels[0].TX = 0
	s.describe(t, "r1", d) // during the transmission
	eventually(t, "PTT is released", func() bool { return !sim.PTT() })
	time.Sleep(500 * time.Millisecond)
	if sim.PTT() {
		t.Error("the radio transmits on a channel that is only for listening")
	}
	if c, _ := adminCall(t, s, "POST", "/api/admin/radios/test", `{"radio":"r1"}`); c != http.StatusConflict {
		t.Errorf("a test transmission got %d", c)
	}
}

// The same channel can have another tactical name on each radio.
func TestTacticalNamesBelongToOneRadio(t *testing.T) {
	s, _ := twoRadios(t)
	a, b := details(1), details(1)
	a.Channels[0].Tactical, b.Channels[0].Tactical = "SAR OPS 1", "SAR OPS 2"
	s.describe(t, "ra", a)
	s.describe(t, "rb", b)
	radios := s.store.State().Radios
	if radios["ra"].Details.Channels[0].Tactical != "SAR OPS 1" || radios["rb"].Details.Channels[0].Tactical != "SAR OPS 2" {
		t.Error("one radio changed the other's tactical name")
	}
}

// Two radios of different network types with the same frequencies still hear
// nothing of each other.
func TestDetailsNeverConnectNetworkTypes(t *testing.T) {
	s, hw := twoRadios(t)
	s.describe(t, "ra", details(1))
	s.describe(t, "rb", details(1))
	hw.sim("b").Call(true)
	eventually(t, "the HAM radio receives", func() bool { _, st, _ := s.radioStatus("rb"); return st.Receiving })
	time.Sleep(400 * time.Millisecond)
	if _, keyed := hw.sim("a").Transmitted(); keyed != 0 {
		t.Error("a HAM call reached RHA68")
	}
}

// A card such as the RIM-Lite cannot change channel, and always reports 1.
func TestTheChannelSetByHandCounts(t *testing.T) {
	d := details(2)
	for _, c := range []struct{ selectable, reported, want int }{{1, 1, 2}, {0, 0, 2}, {7, 1, 1}} {
		l := &radioLink{}
		l.hello.Capabilities.Channels, l.status.Channel = c.selectable, c.reported
		hello, status := l.snapshot()
		if got := channelInUse(d, hello, status); got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}
