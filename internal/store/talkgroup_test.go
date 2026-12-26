// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"slices"
	"testing"
)

func remove(user, talkgroup string) Change {
	return Change{SetMembership: &Membership{User: user, Talkgroup: talkgroup}}
}

func letBack(user, talkgroup string) Change {
	return Change{SetMembership: &Membership{User: user, Talkgroup: talkgroup, Member: true}}
}

func TestRenamingATalkgroupKeepsEverythingElse(t *testing.T) {
	dir := t.TempDir()
	s := founded(t, dir)
	u := user("one", []string{NetworkRHA68}, Grant{"talkgroup:r", RightTalk})
	commit(t, s, Change{AddUser: &u})
	commit(t, s, Change{SetTalkgroupLimit: &TalkLimit{ID: "r", Seconds: 30}})
	before := s.State()
	commit(t, s, Change{RenameTalkgroup: &Rename{ID: "r", Name: "New"}})
	refuse(t, s, "an empty name", Change{RenameTalkgroup: &Rename{ID: "r", Name: " "}})
	refuse(t, s, "an unknown talkgroup", Change{RenameTalkgroup: &Rename{ID: "x", Name: "X"}})
	if before.Talkgroups["r"].Name != "R" {
		t.Error("a published state was changed")
	}
	_ = s.Close()
	s, err := Open(dir, "test", testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if g := s.State().Talkgroups["r"]; g.Name != "New" || g.TalkLimit != 30 || !s.State().Can("one@test", RightTalk, "r") {
		t.Errorf("after renaming and a restart: %+v", g)
	}
}

func TestDeletingATalkgroupTakesItsRightsAway(t *testing.T) {
	s := founded(t, t.TempDir())
	one := user("one", []string{NetworkRHA68}, Grant{"talkgroup:r", RightTalk})
	all := user("all", []string{NetworkRHA68}, Grant{ScopeCluster, RightTalk})
	commit(t, s, Change{AddUser: &one})
	commit(t, s, Change{AddUser: &all})
	commit(t, s, remove("all@test", "r"))
	commit(t, s, Change{AddRadio: &Radio{ID: "hill", Name: "Hill", Network: NetworkRHA68, Talkgroup: "r"}})
	refuse(t, s, "deleting a talkgroup with a radio", Change{RemoveTalkgroup: &Remove{ID: "r"}})
	commit(t, s, Change{RemoveRadio: &Remove{ID: "hill"}})
	commit(t, s, Change{RemoveTalkgroup: &Remove{ID: "r"}})
	refuse(t, s, "deleting it twice", Change{RemoveTalkgroup: &Remove{ID: "r"}})
	st := s.State()
	if _, ok := st.Talkgroups["r"]; ok || len(st.Users["one@test"].Grants) != 0 || len(st.Users["all@test"].NotIn) != 0 {
		t.Errorf("something is left: %+v %+v", st.Users["one@test"], st.Users["all@test"])
	}
	if !st.Can("all@test", RightTalk, "r2") {
		t.Error("the other talkgroup was lost")
	}
}

func TestRemovingAUserFromOneTalkgroup(t *testing.T) {
	s := founded(t, t.TempDir())
	commit(t, s, Change{AddRadio: &Radio{ID: "hill", Name: "Hill", Network: NetworkRHA68, Talkgroup: "r"}})
	for name, scope := range map[string]string{"all": ScopeCluster, "net": "network:RHA68", "one": "talkgroup:r", "radio": "radio:hill"} {
		u := user(name, []string{NetworkRHA68}, Grant{scope, RightListen}, Grant{scope, RightTalk}, Grant{scope, RightChannel})
		commit(t, s, Change{AddUser: &u})
		commit(t, s, remove(name+"@test", "r"))
		refuse(t, s, "removing "+name+" twice", remove(name+"@test", "r"))
		st := s.State()
		if st.Can(name+"@test", RightListen, "r") || st.Can(name+"@test", RightTalk, "r") || st.CanRadio(name+"@test", RightChannel, "hill") {
			t.Errorf("%s still has access", name)
		}
		if wide := name == "all" || name == "net"; st.Can(name+"@test", RightTalk, "r2") != wide {
			t.Errorf("%s: wrong access to the other talkgroup", name)
		}
	}
	names := func() (list []string) {
		for _, m := range s.State().TalkgroupUsers("r") {
			list = append(list, m.User)
			if !m.Removed {
				t.Errorf("%s is not shown as removed", m.User)
			}
		}
		return list
	}
	if got := names(); !slices.Equal(got, []string{"all@test", "net@test"}) {
		t.Errorf("listed: %v", got)
	}
	refuse(t, s, "letting back a user who had only this talkgroup", letBack("one@test", "r"))
	refuse(t, s, "a user of another network type", remove("all@test", "h"))
	refuse(t, s, "an unknown user", remove("nobody", "r"))
	refuse(t, s, "an unknown talkgroup", remove("all@test", "x"))
	commit(t, s, letBack("net@test", "r"))
	if !s.State().Can("net@test", RightTalk, "r") {
		t.Error("the user was not let back")
	}

	// Changing the role must not bring the user back by accident.
	access := func(scope string) Change {
		return Change{SetAccess: &Access{User: "all@test", RHA68Handle: "R", Networks: []string{NetworkRHA68}, Grants: []Grant{{scope, RightListen}}}}
	}
	commit(t, s, access("talkgroup:r2"))
	commit(t, s, access(ScopeCluster))
	if s.State().Can("all@test", RightListen, "r") {
		t.Error("a change of access let the user back")
	}
	commit(t, s, access("talkgroup:r"))
	if !s.State().Can("all@test", RightListen, "r") {
		t.Error("choosing the talkgroup itself did not let the user back")
	}

	// A manager can leave a talkgroup and keeps the management rights.
	commit(t, s, Change{SetAccess: &Access{User: "boss@test", RHA68Handle: "R", Networks: []string{NetworkRHA68}, Grants: []Grant{{ScopeCluster, RightListen}}}})
	commit(t, s, remove("boss@test", "r"))
	if !s.State().Manages("boss@test", RightClusterManager) {
		t.Error("the manager lost the management right")
	}
}
