// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"go.etcd.io/bbolt"
)

func testKey(b byte) ed25519.PrivateKey {
	seed := make([]byte, ed25519.SeedSize)
	seed[0] = b
	return ed25519.NewKeyFromSeed(seed)
}

func user(handle string, networks []string, grants ...Grant) User {
	return User{
		ID: handle + "@test", Name: handle, Email: handle + "@example.com", Phone: "1", Handle: handle,
		RHA68Handle: "R", TOTPSecret: []byte{1}, Networks: networks, Grants: grants,
	}
}

func founded(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir, "test", testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	boss := user("boss", []string{NetworkRHA68}, Grant{ScopeCluster, RightClusterManager})
	commit(t, s, Change{Founded: &Founded{Cluster: Cluster{Name: "Test", RecoveryKey: []byte{1}}, Manager: boss}})
	commit(t, s, Change{AddTalkgroup: &Talkgroup{ID: "r", Name: "R", Network: NetworkRHA68}})
	commit(t, s, Change{AddTalkgroup: &Talkgroup{ID: "r2", Name: "R2", Network: NetworkRHA68}})
	commit(t, s, Change{AddTalkgroup: &Talkgroup{ID: "h", Name: "H", Network: NetworkHAM}})
	return s
}

func commit(t *testing.T, s *Store, c Change) {
	t.Helper()
	if err := s.Commit("test", c, nil); err != nil {
		t.Fatal(err)
	}
}

func refuse(t *testing.T, s *Store, why string, c Change) {
	t.Helper()
	if err := s.Commit("test", c, nil); err == nil {
		t.Errorf("accepted %s", why)
	}
}

func TestStateSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	s := founded(t, dir)
	_ = s.Close()
	s, err := Open(dir, "test", testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if st := s.State(); st.Cluster.Name != "Test" || len(st.Talkgroups) != 3 || len(st.Users) != 1 {
		t.Errorf("state after restart: %+v", st)
	}
}

func TestTamperedLogIsRefused(t *testing.T) {
	key := func(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }
	for name, edit := range map[string]func(b *bbolt.Bucket) error{
		"edited change": func(b *bbolt.Bucket) error {
			var se signedEvent
			_ = json.Unmarshal(b.Get(key(2)), &se)
			se.Body = []byte(strings.Replace(string(se.Body), NetworkRHA68, NetworkHAM, 1))
			v, _ := json.Marshal(se)
			return b.Put(key(2), v)
		},
		"removed change":  func(b *bbolt.Bucket) error { return b.Delete(key(2)) },
		"repeated change": func(b *bbolt.Bucket) error { return b.Put(key(5), b.Get(key(4))) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			_ = founded(t, dir).Close()
			db, err := bbolt.Open(filepath.Join(dir, "lfmconnect.db"), 0o600, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.Update(func(tx *bbolt.Tx) error { return edit(tx.Bucket(bucketEvents)) }); err != nil {
				t.Fatal(err)
			}
			_ = db.Close()
			if s, err := Open(dir, "test", testKey(1)); err == nil {
				_ = s.Close()
				t.Error("the changed log was accepted")
			}
		})
	}
	t.Run("another node's key", func(t *testing.T) {
		dir := t.TempDir()
		_ = founded(t, dir).Close()
		if _, err := Open(dir, "test", testKey(2)); err == nil {
			t.Error("a log signed with another key was accepted")
		}
	})
}

func TestRightsFollowTheTree(t *testing.T) {
	s := founded(t, t.TempDir())
	both := []string{NetworkRHA68, NetworkHAM}
	for _, u := range []User{
		user("cluster", both, Grant{ScopeCluster, RightTalk}),
		user("network", both, Grant{"network:RHA68", RightTalk}),
		user("group", both, Grant{"talkgroup:r", RightTalk}),
		user("nobit", []string{NetworkHAM}, Grant{ScopeCluster, RightTalk}),
	} {
		commit(t, s, Change{AddUser: &u})
	}
	for name, want := range map[string]string{"cluster": "r r2 h", "network": "r r2", "group": "r", "nobit": "h"} {
		var got []string
		for _, tg := range []string{"r", "r2", "h"} {
			if s.State().Can(name+"@test", RightTalk, tg) {
				got = append(got, tg)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s may talk on %v, want %s", name, got, want)
		}
	}
	if s.State().Can("cluster@test", RightChannel, "r") {
		t.Error("the talk right gave the channel right")
	}
	commit(t, s, Change{SetDisabled: &Disable{User: "cluster@test", Disabled: true}})
	if s.State().Can("cluster@test", RightTalk, "r") {
		t.Error("a disabled user may still talk")
	}
}

func TestChannelRightOnOneTalkgroupCoversItsRadios(t *testing.T) {
	s := founded(t, t.TempDir())
	u := user("group", []string{NetworkRHA68}, Grant{"talkgroup:r", RightChannel})
	commit(t, s, Change{AddUser: &u})
	for id, tg := range map[string]string{"in": "r", "out": "r2"} {
		commit(t, s, Change{AddRadio: &Radio{ID: id, Name: id, Network: NetworkRHA68, Talkgroup: tg}})
	}
	if !s.State().CanRadio(u.ID, RightChannel, "in") {
		t.Error("the radio of the user's talkgroup is refused")
	}
	if s.State().CanRadio(u.ID, RightChannel, "out") || s.State().CanRadio(u.ID, RightTalk, "in") {
		t.Error("the right covers too much")
	}
}

func TestInvalidChangesAreRefused(t *testing.T) {
	s := founded(t, t.TempDir())
	refuse(t, s, "a HAM radio in an RHA68 talkgroup",
		Change{AddRadio: &Radio{ID: "x", Name: "X", Network: NetworkHAM, Talkgroup: "r"}})
	dup := user("BOSS", nil)
	dup.ID, dup.Email = "other@test", "other@example.com"
	refuse(t, s, "a handle that differs only in letter case", Change{AddUser: &dup})
	noMFA := user("nomfa", nil, Grant{ScopeCluster, RightClusterManager})
	noMFA.TOTPSecret = nil
	refuse(t, s, "a manager without multi-factor sign-in", Change{AddUser: &noMFA})
	noHandle := user("nohandle", []string{NetworkRHA68})
	noHandle.RHA68Handle = ""
	refuse(t, s, "an RHA68 user without an RHA68 handle", Change{AddUser: &noHandle})
	badScope := user("scope", nil, Grant{"talkgroup:none", RightTalk})
	refuse(t, s, "a right on a talkgroup that does not exist", Change{AddUser: &badScope})
	refuse(t, s, "founding twice", Change{Founded: &Founded{Cluster: Cluster{Name: "B", RecoveryKey: []byte{1}}}})
	refuse(t, s, "enrolling without an offer", Change{EnrolRadio: &Enrol{Radio: "x"}})
	refuse(t, s, "an empty change", Change{})
}

func TestParrotsStayInTestTalkgroups(t *testing.T) {
	s := founded(t, t.TempDir())
	refuse(t, s, "a parrot in an RHA68 talkgroup", Change{SetParrot: &Parrot{Talkgroup: "r", On: true}})
	refuse(t, s, "a new RHA68 talkgroup with a parrot",
		Change{AddTalkgroup: &Talkgroup{ID: "x", Name: "X", Network: NetworkRHA68, Parrot: true}})
	commit(t, s, Change{AddTalkgroup: &Talkgroup{ID: "t", Name: "T", Network: NetworkTEST}})
	commit(t, s, Change{SetParrot: &Parrot{Talkgroup: "t", On: true}})
	if !s.State().Talkgroups["t"].Parrot {
		t.Error("the parrot is missing")
	}
	commit(t, s, Change{SetParrot: &Parrot{Talkgroup: "t"}})
	if s.State().Talkgroups["t"].Parrot {
		t.Error("the parrot is still there")
	}
}

func TestChangingAccessKeepsManagementRights(t *testing.T) {
	s := founded(t, t.TempDir())
	commit(t, s, Change{AddTalkgroup: &Talkgroup{ID: "t", Name: "T", Network: NetworkTEST}})
	u := user("anna", []string{NetworkRHA68}, Grant{ScopeCluster, RightTalk}, Grant{ScopeCluster, RightRadioNodeManager})
	commit(t, s, Change{AddUser: &u})
	access := Access{User: u.ID, Networks: []string{NetworkTEST}, Grants: []Grant{{ScopeCluster, RightTalk}}}
	commit(t, s, Change{SetAccess: &access})
	st := s.State()
	if !st.Can(u.ID, RightTalk, "t") || st.Can(u.ID, RightTalk, "r") || !st.Manages(u.ID, RightRadioNodeManager) {
		t.Errorf("wrong access: %+v", st.Users[u.ID])
	}
	access.Grants = []Grant{{ScopeCluster, RightClusterManager}}
	refuse(t, s, "a management right given as access", Change{SetAccess: &access})
	refuse(t, s, "RHA68 access without an RHA68 handle", Change{SetAccess: &Access{User: u.ID, Networks: []string{NetworkRHA68}}})
}
