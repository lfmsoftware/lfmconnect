// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

const (
	parrotID   = "parrot"
	parrotName = "Parrot"

	packetTime = 20 * time.Millisecond
	// parrotMax and parrotMin limit how much of a call the parrot repeats.
	parrotMax = 30 * time.Second
	parrotMin = 300 * time.Millisecond
	// parrotWait is the pause between the end of a call and the answer.
	parrotWait = 500 * time.Millisecond

	// A radio can hear a parrot on the air, its own or that of another
	// talkgroup. The parrot therefore ignores radios that start right after it
	// has talked, and stops after a few radio calls in a row.
	parrotDeaf       = time.Second
	parrotRadioCalls = 5
	parrotRest       = 10 * time.Minute
)

// parrot is a member of a TEST talkgroup that repeats the latest call. It keeps
// the call in memory only, and only until it has answered.
type parrot struct {
	hub *core.Hub
	log *slog.Logger
	tg  store.Talkgroup

	mu         sync.Mutex
	recording  uint64 // the call being recorded, or 0
	packets    [][]byte
	own        bool // the parrot is talking
	ownEnd     time.Time
	radioCalls int
	radioLast  time.Time
	cancel     context.CancelFunc // ends the answer
}

func newParrot(hub *core.Hub, log *slog.Logger, tg store.Talkgroup) *parrot {
	return &parrot{hub: hub, log: log.With("parrot", tg.Name), tg: tg, cancel: func() {}}
}

func (p *parrot) join() error {
	return p.hub.Join(p.tg.ID, core.Member{
		ID: parrotID, Name: parrotName, Kind: core.KindParrot,
		Networks: []string{store.NetworkTEST}, CanTalk: true, Sink: p,
	})
}

func (p *parrot) leave() {
	p.hub.Leave(p.tg.ID, parrotID)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cancel()
	p.recording, p.packets = 0, nil
}

// RadioMuted implements core.Sink.
func (p *parrot) RadioMuted(string, string, bool) {}

// FloorChanged implements core.Sink.
func (p *parrot) FloorChanged(_ string, f core.Floor) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if f.Spurt != 0 && f.Member == parrotID {
		p.own = true
		return
	}
	p.cancel()
	if p.own {
		p.own, p.ownEnd = false, time.Now()
	}
	packets := p.packets
	p.recording, p.packets = 0, nil
	switch {
	case f.Spurt != 0 && p.answers(f.Kind):
		p.recording = f.Spurt
	case f.Spurt == 0 && len(packets) >= int(parrotMin/packetTime):
		ctx, cancel := context.WithCancel(context.Background())
		p.cancel = cancel
		go p.answer(ctx, packets)
	}
}

// answers reports whether to repeat a call that starts now. The caller holds
// p.mu.
func (p *parrot) answers(k core.Kind) bool {
	now := time.Now()
	if k != core.KindRadio {
		p.radioCalls = 0
		return true
	}
	if now.Sub(p.ownEnd) < parrotDeaf {
		return false
	}
	if now.Sub(p.radioLast) > parrotRest {
		p.radioCalls = 0
	}
	if p.radioCalls >= parrotRadioCalls {
		p.log.Warn("not repeating more radio calls for now, because the radio may be hearing a parrot")
		return false
	}
	p.radioCalls++
	p.radioLast = now
	return true
}

// Audio implements core.Sink.
func (p *parrot) Audio(_ string, spurt uint64, opus []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if spurt == p.recording && len(p.packets) < int(parrotMax/packetTime) {
		p.packets = append(p.packets, slices.Clone(opus))
	}
}

// answer plays a call back. It gives way to anyone who talks.
func (p *parrot) answer(ctx context.Context, packets [][]byte) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(parrotWait):
	}
	spurt, err := p.hub.Talk(p.tg.ID, parrotID, 0)
	if err != nil {
		return
	}
	defer p.hub.Release(p.tg.ID, parrotID)
	ticker := time.NewTicker(packetTime)
	defer ticker.Stop()
	for _, packet := range packets {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		p.hub.Beat(p.tg.ID, parrotID, spurt)
		p.hub.Audio(p.tg.ID, parrotID, packet)
	}
}
