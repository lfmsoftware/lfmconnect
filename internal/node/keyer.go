// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// maxSilence is how long a card may go without delivering audio before the
// transmitter is released. Cards deliver a frame every 20 ms, squelch or not.
const maxSilence = 800 * time.Millisecond

// A transmitter may be on for maxAir in all. Time off the air gives the same
// time back, so ordinary traffic never gets there. When it is used up, the
// transmitter rests for airRest.
const (
	maxAir  = 20 * time.Minute
	airRest = time.Minute
)

// airtime is what must be remembered about a transmitter when its settings
// change, or a control node could get around the limits by changing them.
type airtime struct {
	blocked uint64 // the spurt that may not key the radio any more
	used    time.Duration
	at      time.Time // when used was right
	resting bool
}

// count brings the time on the air up to date. on tells whether the radio has
// been transmitting since the last call.
func (a *airtime) count(on bool, now time.Time) {
	d := now.Sub(a.at)
	if a.at.IsZero() || d < 0 {
		d = 0
	}
	a.at = now
	if on {
		a.used += d
	} else {
		a.used = max(0, a.used-d)
	}
	if a.used >= maxAir {
		a.resting = true
	} else if a.used <= maxAir-airRest {
		a.resting = false
	}
}

// keyer is the only code that keys the transmitter. It applies four rules that
// no control node, setting or driver can override: transmit only while fresh
// beats arrive, only while the card answers, never longer than the time-out
// timer allows, and not too much in all. Each radio has its own.
type keyer struct {
	port  radio.Port
	maxTX time.Duration
	log   *slog.Logger
	now   func() time.Time
	// onTimeout is called when a spurt is cut because the radio has transmitted for
	// too long.
	onTimeout func(spurt uint64)
	// onAir is true from just before the radio is keyed until it is surely
	// released. It can be read while a card blocks everything else.
	onAir atomic.Bool

	mu      sync.Mutex
	tick    uint64
	sentAt  map[uint64]time.Time
	spurt   uint64
	keyedAt time.Time
	fresh   time.Time
	heard   time.Time
	beats   uint64 // the newest beat of this connection
	air     *airtime
}

// frame notes that the card has delivered audio.
func (k *keyer) frame() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.heard = k.now()
}

func newKeyer(port radio.Port, maxTX time.Duration, log *slog.Logger) *keyer {
	return &keyer{
		port: port, maxTX: maxTX, log: log, now: time.Now,
		onTimeout: func(uint64) {},
		sentAt:    map[uint64]time.Time{},
		air:       &airtime{},
	}
}

// nextTick numbers a new tick for the control node to repeat.
func (k *keyer) nextTick() uint64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.tick++
	now := k.now()
	k.sentAt[k.tick] = now
	for t, at := range k.sentAt {
		if now.Sub(at) > link.MaxAge {
			delete(k.sentAt, t)
		}
	}
	return k.tick
}

// beat handles a heartbeat from the control node.
func (k *keyer) beat(b link.Beat) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := k.now()
	k.air.count(k.spurt != 0, now)
	if b.N != 0 {
		if b.N <= k.beats {
			// A later beat has already told what to do. If it said to
			// transmit, only beats after it can keep that going.
			return
		}
		k.beats = b.N
	}
	if b.Spurt == 0 {
		// Releasing is allowed however old the tick is.
		k.release("released")
		return
	}
	at, known := k.sentAt[b.Tick]
	if !known || now.Sub(at) > link.MaxAge || b.Spurt == k.air.blocked || k.air.resting || now.Sub(k.heard) > maxSilence {
		return
	}
	k.fresh = at
	if k.spurt == 0 {
		k.onAir.Store(true)
		if err := k.port.SetPTT(true); errors.Is(err, radio.ErrChanging) {
			return // the next beat tries again
		} else if err != nil {
			k.log.Error("could not key the radio", "error", err)
			return
		}
		k.keyedAt = now
		k.log.Info("transmitting", "spurt", b.Spurt)
	}
	// The time-out timer keeps running when one talker directly follows
	// another, because it also protects the transmitter from overheating.
	k.spurt = b.Spurt
}

// check applies the rules. It must be called often.
func (k *keyer) check() {
	k.mu.Lock()
	if k.spurt == 0 {
		// Repeat the release in case an earlier one failed.
		if k.port.PTT() {
			_ = k.port.SetPTT(false)
		}
		k.onAir.Store(k.port.PTT())
		k.mu.Unlock()
		return
	}
	now := k.now()
	k.air.count(true, now)
	var timedOut uint64
	switch {
	case now.Sub(k.keyedAt) > k.maxTX:
		timedOut, k.air.blocked = k.spurt, k.spurt
		k.release("time-out timer")
	case k.air.resting:
		timedOut, k.air.blocked = k.spurt, k.spurt
		k.release("on the air for too long in all")
	case now.Sub(k.fresh) > link.MaxAge:
		k.release("no fresh heartbeat from the control node")
	case now.Sub(k.heard) > maxSilence:
		k.air.blocked = k.spurt
		k.release("the interface card stopped answering")
	case !k.port.PTT():
		// The card was lost and may be back. This talk spurt stays off the
		// air; the next one keys the radio again.
		k.air.blocked = k.spurt
		k.release("the interface card was lost")
	}
	k.mu.Unlock()
	if timedOut != 0 {
		k.onTimeout(timedOut)
	}
}

// drop releases PTT when the link is lost.
func (k *keyer) drop() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.air.count(k.spurt != 0, k.now())
	k.release("link lost")
	k.beats = 0
}

func (k *keyer) release(why string) {
	if k.spurt == 0 {
		return
	}
	k.spurt = 0
	if err := k.port.SetPTT(false); err != nil {
		k.log.Error("could not release PTT", "error", err)
	}
	k.onAir.Store(k.port.PTT())
	k.log.Info("stopped transmitting", "why", why)
}

// current returns the spurt being transmitted, or 0.
func (k *keyer) current() uint64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.spurt
}
