// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

func TestTokenWarningStartsAWeekBefore(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	in := func(d time.Duration) *time.Time { x := now.Add(d); return &x }
	for _, c := range []struct {
		name          string
		status        tokenStatus
		warn, expired bool
	}{
		{"no token or no end date", tokenStatus{}, false, false},
		{"more than a week left", tokenStatus{Expires: in(tokenWarning + time.Minute)}, false, false},
		{"a week left", tokenStatus{Expires: in(tokenWarning)}, true, false},
		{"a minute left", tokenStatus{Expires: in(time.Minute)}, true, false},
		{"expired since the last check", tokenStatus{Expires: in(-time.Minute)}, true, true},
		{"refused by GitHub", tokenStatus{Refused: true}, true, true},
	} {
		p := c.status.problem(now)
		if (p != nil) != c.warn || p != nil && p.Expired != c.expired {
			t.Errorf("%s: got %+v", c.name, p)
		}
	}
}

func TestEveryoneIsWarnedTwoDaysBefore(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	in := func(d time.Duration) *time.Time { x := now.Add(d); return &x }
	for _, c := range []struct {
		name               string
		status             tokenStatus
		manager, everybody bool
	}{
		{"no end date", tokenStatus{}, false, false},
		{"just over two days left", tokenStatus{Expires: in(tokenWarnAll + time.Minute)}, true, false},
		{"two days left", tokenStatus{Expires: in(tokenWarnAll)}, true, true},
		{"expired", tokenStatus{Expires: in(-time.Minute)}, true, true},
		{"refused by GitHub", tokenStatus{Refused: true}, true, true},
	} {
		p := c.status.problem(now)
		m, d := p.forUser(true), p.forUser(false)
		if (m != nil) != c.manager || (d != nil) != c.everybody {
			t.Errorf("%s: the manager got %+v and a dispatcher %+v", c.name, m, d)
		}
		if m != nil && !m.Replace || d != nil && d.Replace {
			t.Errorf("%s: only the manager should get the steps", c.name)
		}
	}
	// Open pages must hear about it when the two days begin.
	e := in(tokenWarnAll)
	before, after := tokenStatus{Expires: e}.problem(now.Add(-time.Minute)), tokenStatus{Expires: e}.problem(now)
	if before.same(*after) {
		t.Error("the start of the last two days does not count as a change")
	}
}

func TestClusterManagersSeeTheTokenWarningFirst(t *testing.T) {
	s, _ := startServer(t)
	path := filepath.Join(s.cfg.Dir, tokenFile)
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		s.checkToken(time.Now())
	}
	addDispatcher(t, s, "anna")
	addManager := func(id string, right store.Right) *browser {
		t.Helper()
		u := store.User{
			ID: id, Name: id, Email: id + "@example.com", Phone: "1", Handle: id, TOTPSecret: auth.RandomToken(20),
			Grants: []store.Grant{{Scope: store.ScopeCluster, Right: right}},
		}
		if err := s.store.Commit("test", store.Change{AddUser: &u}, nil); err != nil {
			t.Fatal(err)
		}
		return &browser{s: s, user: u}
	}
	boss := addManager("carl", store.RightClusterManager)
	radios := addManager("rita", store.RightRadioNodeManager)
	anna := &browser{s: s, user: s.store.State().Users["anna"]}

	expires := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Second)
	// The form that lfm-token-check writes.
	write(`{"expires": "` + expires.Format("2006-01-02T15:04:05+00:00") + `"}`)
	if p := boss.view().Token; p == nil || p.Expired || !p.Expires.Equal(expires) {
		t.Errorf("the manager got %+v", p)
	}
	if a, r := anna.view().Token, radios.view().Token; a != nil || r != nil {
		t.Errorf("a dispatcher got %+v and a radio node manager %+v", a, r)
	}
	write(`{"refused": true}`)
	if p := boss.view().Token; p == nil || !p.Expired || !p.Replace {
		t.Errorf("after a refusal, the manager got %+v", p)
	}
	if p := anna.view().Token; p == nil || !p.Expired || p.Replace {
		t.Errorf("after a refusal, a dispatcher got %+v", p)
	}
	write(`half a fi`) // keeps the warning
	if boss.view().Token == nil {
		t.Error("an unreadable file removed the warning")
	}
	write(`{}`)
	if p := boss.view().Token; p != nil {
		t.Errorf("with a token that never expires, the manager got %+v", p)
	}
	write(`{"refused": true}`)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s.checkToken(time.Now())
	if p := boss.view().Token; p != nil {
		t.Errorf("without a token, the manager got %+v", p)
	}
}
