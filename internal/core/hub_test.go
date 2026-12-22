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
	muted map[string]bool
}

func (f *fakeSink) FloorChanged(_ string, fl Floor) { f.floor = fl }
func (f *fakeSink) RadioMuted(_, member string, muted bool) {
	if f.muted == nil {
		f.muted = map[string]bool{}
	}
	f.muted[member] = muted
}
func (f *fakeSink) Audio(string, uint64, []byte) { f.audio++ }

type fixture struct {
	*Hub
	t     *testing.T
	clock time.Time
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{Hub: NewHub(slog.New(slog.DiscardHandler)), t: t, clock: time.Now()}
	f.now = func() time.Time { return f.clock }
	if err := f.SetTalkgroup("tg", "RHA68", 0); err != nil {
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
	if _, err := f.Talk("tg", "a", 0); err != nil {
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
	_, _ = f.Talk("tg", "a", 0)
	if _, err := f.Talk("tg", "b", 0); !errors.Is(err, ErrBusy) {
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
	if _, err := f.Talk("tg", "u", 0); err != nil {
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
	spurt, _ := f.Talk("tg", "a", 0)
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
	spurt, _ := f.Talk("tg", "a", 0)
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

func TestTurnEndsAtItsOwnLimit(t *testing.T) {
	f := newFixture(t)
	s := f.join("a", KindUser, "RHA68")
	talk := func(limit, long time.Duration) bool {
		spurt, err := f.Talk("tg", "a", limit)
		if err != nil {
			t.Fatal(err)
		}
		for range long / (500 * time.Millisecond) {
			f.Beat("tg", "a", spurt)
			f.pass(500 * time.Millisecond)
		}
		defer f.Release("tg", "a")
		return s.floor.Spurt == spurt
	}
	if !talk(30*time.Second, 30*time.Second) {
		t.Error("the turn ended before its limit")
	}
	if talk(30*time.Second, 31*time.Second) {
		t.Error("the turn went on past its limit")
	}
	if talk(time.Hour, MaxTalk+time.Second) {
		t.Error("a longer limit than MaxTalk was accepted")
	}
}

func TestRadioThatReceivesTooLongIsMutedUntilItsChannelClears(t *testing.T) {
	f := newFixture(t)
	if err := f.SetTalkgroup("tg", "RHA68", 30*time.Second); err != nil {
		t.Fatal(err)
	}
	f.join("r", KindRadio, "RHA68")
	u := f.join("u", KindUser, "RHA68")
	receive := func(d time.Duration) {
		for range d / (100 * time.Millisecond) {
			f.pass(100 * time.Millisecond)
			f.Audio("tg", "r", []byte{1})
		}
	}
	receive(29 * time.Second)
	if u.floor.Member != "r" || u.muted["r"] {
		t.Fatal("the radio was cut before the limit")
	}
	// A user who talks in between does not give the radio more time.
	_, _ = f.Talk("tg", "u", 0)
	f.Release("tg", "u")
	receive(2 * time.Second)
	if u.floor.Spurt != 0 || !u.muted["r"] {
		t.Fatal("the radio is still heard past the limit")
	}
	heard := u.audio
	receive(5 * time.Minute)
	if u.audio != heard || !u.muted["r"] {
		t.Error("the radio came back although its channel never cleared")
	}
	if late := f.join("late", KindUser, "RHA68"); !late.muted["r"] {
		t.Error("a new member is not told that the radio is muted")
	}
	if _, err := f.Talk("tg", "u", 0); err != nil {
		t.Errorf("a muted radio blocks the talkgroup: %v", err)
	}
	f.Release("tg", "u")
	f.pass(radioHang + time.Millisecond)
	if u.muted["r"] {
		t.Error("the radio is still muted after its channel cleared")
	}
	receive(100 * time.Millisecond)
	if u.floor.Member != "r" || u.audio != heard+1 {
		t.Error("the radio is not heard again")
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
	if err := f.SetTalkgroup("tg", "HAM", 0); !errors.Is(err, ErrNetwork) {
		t.Errorf("a talkgroup changed its network type: %v", err)
	}

	// Go around the check in Join, as a bug might, and test the second barrier.
	f.join("a", KindUser, "RHA68")
	ham := &fakeSink{}
	f.groups["tg"].members["ham"] = Member{ID: "ham", Kind: KindRadio, Networks: []string{"HAM"}, CanTalk: true, Sink: ham}
	_, _ = f.Talk("tg", "a", 0)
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
	if _, err := f.Talk("tg", "l", 0); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("err = %v, want ErrNotAllowed", err)
	}
}

func TestLeavingEndsTheTurn(t *testing.T) {
	f := newFixture(t)
	f.join("a", KindUser, "RHA68")
	b := f.join("b", KindUser, "RHA68")
	_, _ = f.Talk("tg", "a", 0)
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
	if _, err := f.Talk("tg", "p", 0); !errors.Is(err, ErrBusy) {
		t.Errorf("the parrot interrupted a radio: err = %v", err)
	}
	f.pass(time.Second)
	if _, err := f.Talk("tg", "p", 0); err != nil {
		t.Fatal(err)
	}
	f.Audio("tg", "r", []byte{1})
	if r.floor.Member != "p" {
		t.Error("a radio interrupted the parrot")
	}
	if _, err := f.Talk("tg", "u", 0); err != nil || r.floor.Member != "u" {
		t.Errorf("a user could not interrupt the parrot: %v", err)
	}
}
