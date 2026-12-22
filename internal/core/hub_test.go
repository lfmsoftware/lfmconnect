// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package core

import (
	"errors"
	"log/slog"
	"testing"
	"time"
)

type fakeSink struct {
	floor Floor
	audio int
}

func (f *fakeSink) FloorChanged(_ string, fl Floor) { f.floor = fl }
func (f *fakeSink) Audio(string, uint64, []byte)    { f.audio++ }

type fixture struct {
	*Hub
	t     *testing.T
	clock time.Time
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{Hub: NewHub(slog.New(slog.DiscardHandler)), t: t, clock: time.Now()}
	f.now = func() time.Time { return f.clock }
	if err := f.SetTalkgroup("tg", "RHA68"); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) join(id string, k Kind, networks ...string) *fakeSink {
	f.t.Helper()
	s := &fakeSink{}
	if err := f.Join("tg", Member{ID: id, Name: id, Kind: k, Networks: networks, CanTalk: true, Sink: s}); err != nil {
		f.t.Fatal(err)
	}
	return s
}

func (f *fixture) pass(d time.Duration) {
	f.clock = f.clock.Add(d)
	f.Expire()
}

func TestAudioReachesOthersButNeverTheTalker(t *testing.T) {
	f := newFixture(t)
	a, b, r := f.join("a", KindUser, "RHA68"), f.join("b", KindUser, "RHA68"), f.join("r", KindRadio, "RHA68")
	if _, err := f.Talk("tg", "a"); err != nil {
		t.Fatal(err)
	}
	f.Audio("tg", "a", []byte{1})
	f.Audio("tg", "b", []byte{1}) // b does not have the floor
	if a.audio != 0 || b.audio != 1 || r.audio != 1 {
		t.Errorf("packets a=%d b=%d r=%d, want 0 1 1", a.audio, b.audio, r.audio)
	}
}

func TestSecondUserIsRefused(t *testing.T) {
	f := newFixture(t)
	f.join("a", KindUser, "RHA68")
	f.join("b", KindUser, "RHA68")
	_, _ = f.Talk("tg", "a")
	if _, err := f.Talk("tg", "b"); !errors.Is(err, ErrBusy) {
		t.Errorf("err = %v, want ErrBusy", err)
	}
}

func TestUserInterruptsRadioAndRadioReturns(t *testing.T) {
	f := newFixture(t)
	r, u := f.join("r", KindRadio, "RHA68"), f.join("u", KindUser, "RHA68")
	f.Audio("tg", "r", []byte{1})
	if u.floor.Member != "r" {
		t.Fatal("the radio did not get the floor")
	}
	if _, err := f.Talk("tg", "u"); err != nil {
		t.Fatal(err)
	}
	f.Audio("tg", "r", []byte{1})
	if r.floor.Member != "u" {
		t.Fatal("the radio took the floor from a user")
	}
	f.Release("tg", "u")
	f.Audio("tg", "r", []byte{1})
	if u.floor.Member != "r" {
		t.Error("the radio did not get the floor back")
	}
}

func TestFloorEndsWhenHeartbeatsStop(t *testing.T) {
	f := newFixture(t)
	s := f.join("a", KindUser, "RHA68")
	spurt, _ := f.Talk("tg", "a")
	for range 10 {
		f.pass(userSilence / 2)
		f.Beat("tg", "a", spurt)
	}
	if s.floor.Spurt != spurt {
		t.Fatal("the floor ended although heartbeats kept coming")
	}
	f.pass(userSilence + time.Millisecond)
	if s.floor.Spurt != 0 {
		t.Fatal("the floor did not end")
	}
	f.Beat("tg", "a", spurt)
	if s.floor.Spurt != 0 {
		t.Error("a late heartbeat started a new turn")
	}
}

func TestUserTurnHasALimit(t *testing.T) {
	f := newFixture(t)
	s := f.join("a", KindUser, "RHA68")
	spurt, _ := f.Talk("tg", "a")
	for range int(MaxTalk/time.Second) + 1 {
		f.Beat("tg", "a", spurt)
		f.pass(500 * time.Millisecond)
		f.Beat("tg", "a", spurt)
		f.pass(500 * time.Millisecond)
	}
	if s.floor.Spurt != 0 {
		t.Error("the turn went on past the limit")
	}
}

func TestCutRadioMustPauseBeforeItKeysAgain(t *testing.T) {
	f := newFixture(t)
	f.join("stuck", KindRadio, "RHA68")
	other := f.join("other", KindRadio, "RHA68")
	f.Audio("tg", "stuck", []byte{1})
	f.Cancel("tg", other.floor.Spurt)
	for range 100 {
		f.pass(20 * time.Millisecond)
		f.Audio("tg", "stuck", []byte{1})
		if other.floor.Spurt != 0 {
			t.Fatal("a stuck squelch keyed the other radio again")
		}
	}
	f.pass(radioHang + time.Millisecond)
	f.Audio("tg", "stuck", []byte{1})
	if other.floor.Spurt == 0 {
		t.Error("the radio cannot talk after a pause")
	}
}

func TestNetworkTypesNeverMix(t *testing.T) {
	f := newFixture(t)
	err := f.Join("tg", Member{ID: "ham", Kind: KindRadio, Networks: []string{"HAM"}, CanTalk: true, Sink: &fakeSink{}})
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("err = %v, want ErrNetwork", err)
	}
	if err := f.SetTalkgroup("tg", "HAM"); !errors.Is(err, ErrNetwork) {
		t.Errorf("a talkgroup changed its network type: %v", err)
	}

	// Go around the check in Join, as a bug might, and test the second barrier.
	f.join("a", KindUser, "RHA68")
	ham := &fakeSink{}
	f.groups["tg"].members["ham"] = Member{ID: "ham", Kind: KindRadio, Networks: []string{"HAM"}, CanTalk: true, Sink: ham}
	_, _ = f.Talk("tg", "a")
	f.Audio("tg", "a", []byte{1})
	if ham.audio != 0 {
		t.Error("audio passed from RHA68 to HAM")
	}
	f.Release("tg", "a")
	heard := &fakeSink{}
	f.groups["tg"].members["b"] = Member{ID: "b", Kind: KindUser, Networks: []string{"RHA68"}, Sink: heard}
	f.Audio("tg", "ham", []byte{1})
	if heard.audio != 0 {
		t.Error("audio passed from HAM to RHA68")
	}
}

func TestMemberWithoutTalkRightIsRefused(t *testing.T) {
	f := newFixture(t)
	_ = f.Join("tg", Member{ID: "l", Kind: KindUser, Networks: []string{"RHA68"}, Sink: &fakeSink{}})
	if _, err := f.Talk("tg", "l"); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("err = %v, want ErrNotAllowed", err)
	}
}

func TestLeavingEndsTheTurn(t *testing.T) {
	f := newFixture(t)
	f.join("a", KindUser, "RHA68")
	b := f.join("b", KindUser, "RHA68")
	_, _ = f.Talk("tg", "a")
	f.Leave("tg", "a")
	if b.floor.Spurt != 0 {
		t.Error("the floor stayed with a member who left")
	}
}

func TestParrotGivesWayToUsersAndNeverInterrupts(t *testing.T) {
	f := newFixture(t)
	f.join("p", KindParrot, "RHA68")
	r := f.join("r", KindRadio, "RHA68")
	f.join("u", KindUser, "RHA68")
	f.Audio("tg", "r", []byte{1})
	if _, err := f.Talk("tg", "p"); !errors.Is(err, ErrBusy) {
		t.Errorf("the parrot interrupted a radio: err = %v", err)
	}
	f.pass(time.Second)
	if _, err := f.Talk("tg", "p"); err != nil {
		t.Fatal(err)
	}
	f.Audio("tg", "r", []byte{1})
	if r.floor.Member != "p" {
		t.Error("a radio interrupted the parrot")
	}
	if _, err := f.Talk("tg", "u"); err != nil || r.floor.Member != "u" {
		t.Errorf("a user could not interrupt the parrot: %v", err)
	}
}
