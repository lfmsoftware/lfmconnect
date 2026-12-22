// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// startSeveral makes an RHA68 talkgroup "tg" with bo, a TEST talkgroup "test"
// with cy, and anna, who may talk in both.
func startSeveral(t *testing.T) (s *Server, anna, bo, cy *testClient) {
	t.Helper()
	s, _ = startServer(t)
	for name, networks := range map[string][]string{
		"anna": {store.NetworkRHA68, store.NetworkTEST}, "bo": {store.NetworkRHA68}, "cy": {store.NetworkTEST},
	} {
		addDispatcher(t, s, name)
		access := store.Access{User: name, RHA68Handle: name, Networks: networks, Grants: s.store.State().Users[name].Grants}
		if err := s.store.Commit("test", store.Change{SetAccess: &access}, nil); err != nil {
			t.Fatal(err)
		}
	}
	tg := store.Talkgroup{ID: "test", Name: "Test", Network: store.NetworkTEST}
	if err := s.store.Commit("test", store.Change{AddTalkgroup: &tg}, nil); err != nil {
		t.Fatal(err)
	}
	s.syncHub()
	return s, dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo"), dialDispatcher(t, s, "cy")
}

func (c *testClient) pttSeveral(on bool) {
	c.mu.Lock()
	tick := c.tick
	c.mu.Unlock()
	c.send(map[string]any{"ptt": map[string]any{"talkgroups": []string{"tg", "test"}, "on": on, "tick": tick}})
}

// mine lists where the client is talking.
func (c *testClient) mine() (list string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, tg := range c.state.Talkgroups {
		if tg.Mine {
			list += tg.ID + " "
		}
	}
	return list
}

func TestOneVoiceReachesSeveralTalkgroupsButNothingCrosses(t *testing.T) {
	_, anna, bo, cy := startSeveral(t)
	anna.pttSeveral(true)
	eventually(t, "anna may talk in both", func() bool { return anna.mine() == "tg test " })
	anna.speak(500 * time.Millisecond)
	if bo.heardOn("tg") < 15 || cy.heardOn("test") < 15 {
		t.Errorf("bo heard %d packets and cy %d, want about 25", bo.heardOn("tg"), cy.heardOn("test"))
	}
	anna.pttSeveral(false)
	eventually(t, "both turns end", func() bool { return bo.talkgroup().Talker == "" && cy.talkgroup().Talker == "" })

	// cy's voice reaches anna, who listens to both, and nobody in the other one.
	before := bo.heardOn("tg")
	cy.pttOn("test", true)
	eventually(t, "cy may talk", func() bool { return cy.mine() == "test " })
	cy.speak(500 * time.Millisecond)
	if anna.heardOn("test") < 15 {
		t.Errorf("anna heard %d packets from cy, want about 25", anna.heardOn("test"))
	}

	// Now anna talks as well. Only the free talkgroup gets it.
	fromCy := cy.heardOn("test")
	anna.pttSeveral(true)
	eventually(t, "anna talks in the free talkgroup", func() bool { return anna.mine() == "tg " })
	eventually(t, "anna is told about the busy one", func() bool {
		anna.mu.Lock()
		defer anna.mu.Unlock()
		return anna.denied != ""
	})
	if bo.heardOn("tg") != before {
		t.Error("a voice crossed from one network type to the other")
	}
	cy.speak(300 * time.Millisecond)
	if bo.heardOn("tg") != before {
		t.Error("a voice crossed while a dispatcher talked")
	}
	anna.speak(300 * time.Millisecond)
	if bo.heardOn("tg") == before || cy.heardOn("test") != fromCy {
		t.Error("anna's voice went to the wrong talkgroup")
	}
}

func TestTurnsInSeveralTalkgroupsEndSeparately(t *testing.T) {
	s, anna, bo, cy := startSeveral(t)
	anna.pttSeveral(true)
	eventually(t, "anna may talk in both", func() bool { return anna.mine() == "tg test " })
	s.hub.Cancel("tg", spurtIn(s, "tg")) // as when a radio's time-out timer cuts it
	eventually(t, "one turn ends", func() bool { return anna.mine() == "test " })
	before := cy.heardOn("test")
	anna.speak(500 * time.Millisecond)
	if bo.heardOn("tg") != 0 || cy.heardOn("test") < before+15 {
		t.Error("the remaining turn did not go on by itself")
	}
	anna.pttSeveral(false)
	eventually(t, "the turn ends", func() bool { return anna.mine() == "" })

	anna.pttSeveral(true)
	eventually(t, "anna may talk in both again", func() bool { return anna.mine() == "tg test " })
	anna.mu.Lock()
	anna.silent = true
	anna.mu.Unlock()
	eventually(t, "both turns end without heartbeats", func() bool {
		return bo.talkgroup().Talker == "" && cy.talkgroup().Talker == ""
	})
}

func spurtIn(s *Server, tg string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	for b := range s.browsers {
		if spurt := b.turns()[tg]; spurt != 0 {
			return spurt
		}
	}
	return 0
}
