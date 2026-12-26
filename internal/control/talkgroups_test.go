// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// asChief sends a management request as the user "chief" of startParrot.
func asChief(t *testing.T, s *Server, path, body string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://example.com/api/admin/"+path, strings.NewReader(body))
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: testSession(t, s, "chief")}) //nolint:gosec // a request cookie has no attributes
	w := httptest.NewRecorder()
	s.webHandler().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func (s *Server) audited(t *testing.T, action, detail string) func() bool {
	return func() bool {
		list, err := s.store.RecentAudit(100)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range list {
			if e.Action == action && e.Detail == detail {
				return true
			}
		}
		return false
	}
}

func TestRenamingDoesNotCutACall(t *testing.T) {
	s := startParrot(t)
	anna := dialDispatcher(t, s, "anna")
	anna.pttOn("test", true)
	eventually(t, "anna may talk", func() bool { return anna.in("test").Mine })
	if c, b := asChief(t, s, "talkgroups/rename", `{"talkgroup":"test","name":" Practice "}`); c != http.StatusOK {
		t.Fatal(c, b)
	}
	eventually(t, "anna sees the new name", func() bool { return anna.in("test").Name == "Practice" })
	if !anna.in("test").Mine {
		t.Error("the call was cut")
	}
	eventually(t, "it is in the log", s.audited(t, "renamed talkgroup", "Test → Practice"))
}

func TestDeletingATalkgroupEndsItsCall(t *testing.T) {
	s := startParrot(t)
	anna := dialDispatcher(t, s, "anna")
	anna.pttOn("test", true)
	eventually(t, "anna may talk", func() bool { return anna.in("test").Mine })
	if c, b := asChief(t, s, "talkgroups/remove", `{"talkgroup":"test"}`); c != http.StatusOK {
		t.Fatal(c, b)
	}
	eventually(t, "the call ends, with the old name in the log", s.audited(t, "stopped talking", "Test"))
	eventually(t, "the connection is closed", func() bool { s.mu.Lock(); defer s.mu.Unlock(); return len(s.browsers) == 0 })
	if _, err := s.hub.Talk("test", parrotID, 0); err == nil {
		t.Error("the talkgroup still works")
	}
	again := dialDispatcher(t, s, "anna")
	if again.in("test").ID != "" {
		t.Error("the talkgroup is still shown")
	}
}

func TestATalkgroupWithARadioIsNotDeleted(t *testing.T) {
	s := startParrot(t)
	s.change(t, store.Change{AddRadio: &store.Radio{ID: "hill", Name: "Hill", Network: store.NetworkTEST, Talkgroup: "test"}})
	c, b := asChief(t, s, "talkgroups/remove", `{"talkgroup":"test"}`)
	if c != http.StatusBadRequest || !strings.Contains(b, "Remove the radios of this talkgroup first.") {
		t.Errorf("%d %s", c, b)
	}
}

func TestRemovingAUserCutsOnlyThatUser(t *testing.T) {
	s := startParrot(t)
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.pttOn("test", true)
	eventually(t, "bo hears anna", func() bool { return bo.in("test").Talker == "anna" })
	if c, b := asChief(t, s, "talkgroups/member", `{"user":"anna","talkgroup":"test","member":false}`); c != http.StatusOK {
		t.Fatal(c, b)
	}
	eventually(t, "anna's call ends", func() bool { return bo.in("test").Talker == "" })
	eventually(t, "only bo is connected", func() bool { s.mu.Lock(); defer s.mu.Unlock(); return len(s.browsers) == 1 })
	again := dialDispatcher(t, s, "anna")
	if again.in("test").ID != "" {
		t.Error("anna still sees the talkgroup")
	}
	if c, b := asChief(t, s, "talkgroups/member", `{"user":"anna","talkgroup":"test","member":true}`); c != http.StatusOK {
		t.Fatal(c, b)
	}
	eventually(t, "anna may listen again", func() bool { return s.store.State().Can("anna", store.RightListen, "test") })
	eventually(t, "both are in the log", func() bool {
		return s.audited(t, "removed user from talkgroup", "anna: Test")() && s.audited(t, "let user back into talkgroup", "anna: Test")()
	})
}

func TestAUserCanBeLeftWithoutTalkgroups(t *testing.T) {
	s := startParrot(t)
	if c, b := asChief(t, s, "users/access", `{"user":"anna","networks":["TEST"],"role":"operator","scope":"none"}`); c != http.StatusOK {
		t.Fatal(c, b)
	}
	if s.store.State().Can("anna", store.RightListen, "test") {
		t.Error("anna still has access")
	}
	eventually(t, "it is in the log", s.audited(t, "changed access", "anna: no talkgroups, TEST"))
}

func TestTalkgroupChangesNeedAClusterManager(t *testing.T) {
	s := startParrot(t)
	addRadioManager(t, s)
	for _, path := range []string{"rename", "remove", "member"} {
		if c, _ := adminCall(t, s, http.MethodPost, "/api/admin/talkgroups/"+path, `{"talkgroup":"test","name":"X","user":"anna"}`); c != http.StatusForbidden {
			t.Errorf("%s: %d", path, c)
		}
	}
	if _, b := adminCall(t, s, http.MethodGet, "/api/admin", ""); strings.Contains(b, `"members"`) {
		t.Error("a radio node manager sees the members")
	}
}

func TestTalkgroupChangesReachEveryControlNode(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	addDispatcher(t, c.main, "bo")
	for _, id := range []string{"a", "b"} {
		c.main.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: id, Name: id, Network: store.NetworkRHA68}})
	}
	eventually(t, "the changes are copied", func() bool { return sameLog(c.main, c.other) })
	c.other.syncHub()
	anna, bo := dialDispatcher(t, c.other, "anna"), dialDispatcher(t, c.main, "bo")

	anna.pttOn("a", true)
	eventually(t, "bo hears anna", func() bool { return bo.in("a").Talker != "" })
	c.main.change(t, store.Change{SetMembership: &store.Membership{User: "anna", Talkgroup: "a"}})
	eventuallyIn(t, 3*time.Second, "anna's call ends", func() bool { return bo.in("a").Talker == "" })

	bo.pttOn("b", true)
	eventually(t, "bo may talk", func() bool { return bo.in("b").Mine })
	c.main.change(t, store.Change{RemoveTalkgroup: &store.Remove{ID: "b"}})
	eventually(t, "the talkgroup is gone everywhere", func() bool {
		_, err := c.other.hub.Talk("b", "x", 0)
		_, err2 := c.main.hub.Talk("b", "x", 0)
		return err != nil && err2 != nil && err.Error() == "no such talkgroup" && err2.Error() == "no such talkgroup"
	})
}
