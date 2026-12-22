// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"net/http"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

func (c *testClient) in(tg string) viewTalkgroup {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, x := range c.state.Talkgroups {
		if x.ID == tg {
			return x
		}
	}
	return viewTalkgroup{}
}

func TestTalkLimitCoversTheWholeCall(t *testing.T) {
	if core.MaxTalk != store.MaxTalkLimit*time.Second {
		t.Error("the limits of the hub and the configuration differ")
	}
	s, anna, _, _ := startSeveral(t)
	eventually(t, "the default is shown", func() bool { return anna.in("tg").TalkLimit == store.DefaultTalkLimit })
	s.change(t, store.Change{SetTalkgroupLimit: &store.TalkLimit{ID: "tg", Seconds: 90}})
	s.change(t, store.Change{SetTalkgroupLimit: &store.TalkLimit{ID: "test", Seconds: 20}})
	eventually(t, "the new limits are shown", func() bool { return anna.in("tg").TalkLimit == 90 && anna.in("test").TalkLimit == 20 })

	anna.pttSeveral(true)
	eventually(t, "both turns have the smallest limit", func() bool {
		return anna.mine() == "tg test " && anna.in("tg").TalkLimit == 20 && anna.in("test").TalkLimit == 20
	})
	s.change(t, store.Change{SetTalkgroupLimit: &store.TalkLimit{ID: "test", Seconds: 30}})
	eventually(t, "a change waits for the next turn", func() bool { return s.store.State().TalkLimit("test") == 30 && anna.in("test").TalkLimit == 20 })
	anna.pttSeveral(false)
	eventually(t, "the talkgroups have their own limits again", func() bool { return anna.in("tg").TalkLimit == 90 && anna.in("test").TalkLimit == 30 })
}

func TestAUserIsToldThatTheTimeRanOut(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	anna := dialDispatcher(t, s, "anna")
	for range 2 {
		anna.ptt(true)
		eventually(t, "anna may talk", func() bool {
			tg := anna.in("tg")
			return tg.Mine && !tg.LimitReached && tg.TalkLeft > 50_000 && tg.TalkLeft <= 60_000
		})
		s.hub.Cancel("tg", spurtIn(s, "tg")) // not the time limit
		eventually(t, "the turn is cut", func() bool { return !anna.in("tg").Mine })
		if anna.in("tg").LimitReached {
			t.Error("another reason is shown as the time limit")
		}
	}
	anna.ptt(true)
	eventually(t, "anna may talk", func() bool { return anna.in("tg").Mine })
	for b := range s.browsers { // as if the turn had started a minute ago
		b.mu.Lock()
		f := b.floors["tg"]
		f.Since = f.Since.Add(-time.Minute)
		b.floors["tg"] = f
		b.mu.Unlock()
	}
	s.hub.Cancel("tg", spurtIn(s, "tg"))
	eventually(t, "anna is told", func() bool { return !anna.in("tg").Mine && anna.in("tg").LimitReached })
}

func TestRadiosShortenTheTalkLimit(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	s.change(t, store.Change{AddUser: &store.User{
		ID: "radios", Name: "R", Email: "r@example.com", Phone: "1", Handle: "radios", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager}},
	}})
	anna := dialDispatcher(t, s, "anna")
	startNode(t, s, "r1", 40*time.Second)
	eventually(t, "the node's timer counts", func() bool { return anna.in("tg").TalkLimit == 40 })
	if c, b := adminCall(t, s, "POST", "/api/admin/radios/limit", `{"radio":"r1","seconds":15}`); c != http.StatusOK {
		t.Fatalf("setting a limit: %d %s", c, b)
	}
	eventually(t, "the radio's limit counts", func() bool { return anna.in("tg").TalkLimit == 15 })
	if c, _ := adminCall(t, s, "POST", "/api/admin/radios/limit", `{"radio":"r1","seconds":5}`); c == http.StatusOK {
		t.Error("a limit out of range was accepted")
	}
	if c, _ := adminCall(t, s, "POST", "/api/admin/talkgroups/limit", `{"talkgroup":"tg","seconds":30}`); c != http.StatusForbidden {
		t.Errorf("a radio node manager changed a talkgroup: %d", c)
	}
}

func TestDispatchersSeeThatARadioTimedOut(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	anna := dialDispatcher(t, s, "anna")
	sim := startNode(t, s, "r1", time.Minute)
	if err := s.hub.SetTalkgroup("tg", store.NetworkRHA68, time.Second); err != nil {
		t.Fatal(err)
	}
	timedOut := func() bool {
		tg := anna.in("tg")
		return len(tg.Radios) == 1 && tg.Radios[0].TimedOut && tg.Radios[0].Receiving && tg.Talker == ""
	}
	sim.Call(true)
	eventually(t, "anna hears the radio", func() bool { return anna.in("tg").ByRadio && !timedOut() })
	eventually(t, "the radio is muted", timedOut)
	time.Sleep(200 * time.Millisecond) // what was already on its way
	heard := anna.heardOn("tg")
	time.Sleep(600 * time.Millisecond)
	if !timedOut() || anna.heardOn("tg") != heard {
		t.Error("the radio is heard although its channel has not cleared")
	}
	sim.Call(false)
	eventually(t, "the channel has cleared", func() bool { return !anna.in("tg").Radios[0].TimedOut })
	sim.Call(true)
	eventually(t, "the radio is heard again", func() bool { return anna.heardOn("tg") > heard+5 })
}
