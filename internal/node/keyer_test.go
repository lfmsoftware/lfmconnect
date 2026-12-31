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

// changingPort is still changing channel the first time it is keyed.
type changingPort struct {
	radio.Port
	ready bool
}

func (p *changingPort) SetPTT(on bool) error {
	if on && !p.ready {
		p.ready = true
		return radio.ErrChanging
	}
	return p.Port.SetPTT(on)
}

func TestKeysWhenTheChannelHasChanged(t *testing.T) {
	k := newKeyerTest(t, time.Minute)
	k.port = &changingPort{Port: k.sim}
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.pass(link.BeatInterval)
	k.want(t, false, "while the channel changes")
	if k.onAir.Load() || k.current() != 0 {
		t.Error("the radio counts as transmitting")
	}
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.want(t, true, "after the next beat")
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

// A control node that is taken over could start a new spurt after each cut.
func TestNewSpurtsDoNotKeepTheTransmitterOn(t *testing.T) {
	k := newKeyerTest(t, 2*time.Minute)
	spurt := uint64(1)
	k.onTimeout = func(uint64) { spurt++ }
	var on, longest, rest time.Duration
	for passed := time.Duration(0); passed < 2*time.Hour; passed += link.BeatInterval {
		k.beat(link.Beat{Tick: k.nextTick(), Spurt: spurt})
		k.pass(link.BeatInterval)
		if k.sim.PTT() {
			on += link.BeatInterval
			longest, rest = max(longest, on), 0
		} else if rest += link.BeatInterval; rest >= airRest {
			on = 0
		}
	}
	if longest < maxAir-time.Minute || longest > maxAir+time.Second {
		t.Errorf("on the air for %v before the first rest", longest)
	}
}

func TestOrdinaryTrafficNeverHasToRest(t *testing.T) {
	k := newKeyerTest(t, 2*time.Minute)
	for call := range uint64(200) { // 20 s of speech and 20 s of listening
		for i := range 200 {
			b := link.Beat{Tick: k.nextTick()}
			if i < 100 {
				b.Spurt = call + 1
			}
			k.beat(b)
			k.want(t, i < 100, "in ordinary traffic")
			k.pass(link.BeatInterval)
		}
	}
}

func TestNewSettingsDoNotLiftTheLimits(t *testing.T) {
	old := newKeyerTest(t, time.Second)
	for range 10 {
		old.beat(link.Beat{Tick: old.nextTick(), Spurt: 7})
		old.pass(link.BeatInterval)
	}
	old.want(t, false, "after the time-out")

	m := &Manager{air: map[string]*airtime{"card": old.air}}
	k := newKeyerTest(t, time.Second)
	k.clock, k.air = old.clock, m.airOf("card")
	k.frame()
	k.beat(link.Beat{Tick: k.nextTick(), Spurt: 7})
	k.want(t, false, "for the same spurt after new settings")
	if k.air.used == 0 {
		t.Error("the time on the air was forgotten")
	}
	if m.airOf("other") == k.air {
		t.Error("two cards share their time on the air")
	}
}
