// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// startParrot gives anna and bo access to one TEST talkgroup with a parrot.
func startParrot(t *testing.T) *Server {
	t.Helper()
	s, _ := startServer(t)
	chief := store.User{
		ID: "chief", Name: "Chief", Email: "chief@example.com", Phone: "1", Handle: "chief", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}
	if err := s.store.Commit("test", store.Change{AddUser: &chief}, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"anna", "bo"} {
		addDispatcher(t, s, name)
		body := `{"user":"` + name + `","networks":["TEST"],"role":"operator","scope":"cluster"}`
		w := httptest.NewRecorder()
		s.setAccess(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(body)), chief)
		if w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	err := s.store.Commit("test", store.Change{AddTalkgroup: &store.Talkgroup{
		ID: "test", Name: "Test", Network: store.NetworkTEST, Parrot: true,
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the parrot is there", func() bool {
		_, err := s.hub.Talk("test", parrotID, 0)
		s.hub.Release("test", parrotID)
		return err == nil
	})
	return s
}

func (c *testClient) heardOn(tg string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.heard[tg]
}

func (c *testClient) pttOn(tg string, on bool) {
	c.mu.Lock()
	tick := c.tick
	c.mu.Unlock()
	c.send(map[string]any{"ptt": map[string]any{"talkgroup": tg, "on": on, "tick": tick}})
}

func TestParrotRepeatsToEveryoneOnce(t *testing.T) {
	s := startParrot(t)
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	if x := anna.talkgroup().Terminals; len(x) == 0 || x[0].Name != parrotName {
		t.Errorf("the parrot is not shown: %+v", x)
	}
	anna.pttOn("test", true)
	eventually(t, "anna may talk", func() bool { return anna.talkgroup().Mine })
	anna.speak(time.Second)
	anna.pttOn("test", false)
	eventually(t, "the parrot talks", func() bool { return anna.talkgroup().Talker == parrotName })
	eventually(t, "the parrot stops", func() bool { return anna.talkgroup().Talker == "" })
	own, both := anna.heardOn("test"), bo.heardOn("test")
	if own < 35 || both < own+35 {
		t.Errorf("anna heard %d packets and bo %d, want about 50 and 100", own, both)
	}
	time.Sleep(3 * parrotWait)
	if anna.heardOn("test") != own {
		t.Error("the parrot answered itself")
	}
}

func TestParrotGivesWay(t *testing.T) {
	s := startParrot(t)
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.pttOn("test", true)
	eventually(t, "anna may talk", func() bool { return anna.talkgroup().Mine })
	anna.speak(2 * time.Second)
	anna.pttOn("test", false)
	eventually(t, "the parrot talks", func() bool { return bo.talkgroup().Talker == parrotName })
	bo.pttOn("test", true)
	eventually(t, "bo may talk", func() bool { return bo.talkgroup().Mine })
	before := bo.heardOn("test")
	time.Sleep(300 * time.Millisecond)
	if bo.heardOn("test") > before+1 {
		t.Error("the parrot kept talking")
	}
}

func TestParrotDoesNotAnswerForeverOnTheAir(t *testing.T) {
	p := newParrot(nil, slog.New(slog.DiscardHandler), store.Talkgroup{})
	if p.ownEnd = time.Now(); p.answers(core.KindRadio) {
		t.Error("a radio that heard the parrot was answered")
	}
	p.ownEnd = time.Time{}
	n := 0
	for range 50 {
		if p.answers(core.KindRadio) {
			n++
		}
	}
	if n != parrotRadioCalls {
		t.Errorf("answered %d radio calls in a row, want %d", n, parrotRadioCalls)
	}
	if !p.answers(core.KindUser) || !p.answers(core.KindRadio) {
		t.Error("the parrot stayed quiet after a dispatcher talked")
	}
}
