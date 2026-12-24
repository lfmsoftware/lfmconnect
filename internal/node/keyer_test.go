// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"log/slog"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

type keyerTest struct {
	*keyer
	sim   *radio.Sim
	clock time.Time
	// silent makes the card stop delivering audio.
	silent bool
}

func newKeyerTest(t *testing.T, maxTX time.Duration) *keyerTest {
	sim := radio.NewSim(radio.SimOptions{})
	t.Cleanup(func() { _ = sim.Close() })
	k := &keyerTest{keyer: newKeyer(sim, maxTX, slog.New(slog.DiscardHandler)), sim: sim, clock: time.Now()}
	k.now = func() time.Time { return k.clock }
	k.frame()
	return k
}

func (k *keyerTest) pass(d time.Duration) {
	k.clock = k.clock.Add(d)
	if !k.silent {
		k.frame()
	}
	k.check()
}

func (k *keyerTest) want(t *testing.T, on bool, when string) {
	t.Helper()
	if k.sim.PTT() != on {
		t.Fatalf("PTT is %v %s, want %v", !on, when, on)
	}
}

func TestPTTFollowsHeartbeats(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	for range 20 {
		k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
		k.pass(link.BeatInterval)
		k.want(t, true, "while beats arrive")
	}
	k.pass(link.MaxAge + time.Millisecond)
	k.want(t, false, "after the beats stopped")
}

func TestReleaseWorksAtOnce(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.want(t, true, "after a beat")
	k.beat(link.Beat{})
	k.want(t, false, "after a release")
}

func TestOldOrInventedTicksDoNotKey(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	old := k.nextTick()
	k.pass(link.MaxAge + time.Millisecond)
	k.beat(link.Beat{Tick: old, Spurt: 7})
	k.want(t, false, "after a delayed beat")
	k.beat(link.Beat{Tick: old + 100, Spurt: 7})
	k.want(t, false, "after a beat with a tick that was never sent")
	k.beat(link.Beat{Spurt: 7})
	k.want(t, false, "after a beat without a tick")
}

func TestTimeoutTimerCutsAndLocksOut(t *testing.T) {
	k := newKeyerTest(t, time.Second)
	var cut uint64
	k.onTimeout = func(s uint64) { cut = s }
	for range 20 {
		k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
		k.pass(link.BeatInterval)
	}
	k.want(t, false, "after the time-out")
	if cut != 7 {
		t.Errorf("reported spurt %d, want 7", cut)
	}
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 8})
	k.want(t, true, "for the next talk spurt")
}

func TestTimeoutTimerRunsAcrossTalkers(t *testing.T) {
	k := newKeyerTest(t, time.Second)
	cut := false
	k.onTimeout = func(uint64) { cut = true }
	for spurt := range uint64(10) {
		k.beat(link.Beat{Tick: k.nextTick(), Spurt: spurt + 1})
		k.pass(link.BeatInterval)
	}
	if !cut {
		t.Error("changing talkers kept the transmitter on past the time-out")
	}
}

func TestLostLinkAndLostCardReleasePTT(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.drop()
	k.want(t, false, "after the link was lost")

	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 8})
	k.sim.LoseDevice(true)
	k.sim.LoseDevice(false)
	k.want(t, false, "after the card was lost")
}

func TestSilentCardReleasesPTT(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.want(t, true, "after a beat")
	k.silent = true
	for range 5 {
		k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
		k.pass(link.BeatInterval)
	}
	k.want(t, false, "after the card stopped delivering audio")
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 8})
	k.want(t, false, "for a new talk spurt while the card is silent")
}

func TestReturningCardWaitsForTheNextSpurt(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.sim.LoseDevice(true)
	k.pass(20 * time.Millisecond)
	k.sim.LoseDevice(false)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.want(t, false, "in the spurt that lost its card")
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 8})
	k.want(t, true, "in the next spurt")
}

func TestOvertakenBeatsChangeNothing(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7, N: 2})
	k.beat(link.Beat{Tick: k.nextTick(), N: 1})
	k.want(t, true, "after a release from before the turn")
	k.beat(link.Beat{Tick: k.nextTick(), N: 4})
	k.want(t, false, "after a release")
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7, N: 3})
	k.want(t, false, "after a beat from before the release")
	k.drop()
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 8, N: 1})
	k.want(t, true, "on a new connection, whose beats start from 1")
}
