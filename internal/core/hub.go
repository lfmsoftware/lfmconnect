// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package core routes audio between the members of each talkgroup and decides
// who may talk.
//
// This first version has one floor mode, single talker, and forwards Opus
// packets without decoding them. A member never gets its own audio back, which
// is the same rule (mix-minus) that a later mixer will follow.
package core

import (
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Kind is the type of a member. A higher kind may interrupt a lower one.
type Kind int

// Member kinds in order of priority.
const (
	KindRadio Kind = iota
	// KindParrot is not interrupted by radios, because a radio may hear the
	// parrot on the air. It never interrupts anyone itself.
	KindParrot
	KindUser
)

const (
	// userSilence ends a user's turn when PTT heartbeats stop.
	userSilence = 700 * time.Millisecond
	// radioHang bridges short squelch drops in a weak signal.
	radioHang = 300 * time.Millisecond
	// MaxTalk ends a user's turn. Radio nodes also have their own timer.
	MaxTalk = 3 * time.Minute
)

// Reasons why a member cannot talk or join.
var (
	ErrBusy       = errors.New("someone else is talking")
	ErrNotAllowed = errors.New("no permission to talk here")
	ErrNetwork    = errors.New("network types must not be connected")
	ErrUnknown    = errors.New("no such talkgroup")
)

// Floor says who is talking. Spurt 0 means nobody is.
type Floor struct {
	Spurt  uint64
	Member string
	Name   string
	Kind   Kind
	Since  time.Time
}

// Sink receives what happens in a talkgroup. The hub calls it while holding its
// lock, so implementations must return at once and must not call the hub.
type Sink interface {
	FloorChanged(talkgroup string, f Floor)
	Audio(talkgroup string, spurt uint64, opus []byte)
}

// Member is one participant in a talkgroup.
type Member struct {
	ID       string
	Name     string
	Kind     Kind
	Networks []string
	CanTalk  bool
	Sink     Sink
}

type group struct {
	network string
	members map[string]Member
	floor   Floor
	heard   time.Time
	// cut holds radios whose call was cancelled, with the time of their
	// latest audio. They must pause before they can start a new call, or a
	// stuck squelch would key the transmitter again at once.
	cut map[string]time.Time
}

// Hub holds every talkgroup of a control node.
type Hub struct {
	log *slog.Logger
	now func() time.Time

	mu     sync.Mutex
	groups map[string]*group
	spurt  uint64
}

// NewHub returns an empty hub. Spurt numbers start from the clock, so they stay
// unique when the control node restarts.
func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		log:    log,
		now:    time.Now,
		groups: map[string]*group{},
		spurt:  uint64(time.Now().UnixMicro()), //nolint:gosec // the clock is after 1970
	}
}

// SetTalkgroup creates a talkgroup. The network type of an existing talkgroup
// cannot change.
func (h *Hub) SetTalkgroup(id, network string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[id]; ok {
		if g.network != network {
			return ErrNetwork
		}
		return nil
	}
	h.groups[id] = &group{network: network, members: map[string]Member{}, cut: map[string]time.Time{}}
	return nil
}

// Join adds a member, or replaces the member with the same ID.
func (h *Hub) Join(talkgroup string, m Member) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	g, ok := h.groups[talkgroup]
	if !ok {
		return ErrUnknown
	}
	if !slices.Contains(m.Networks, g.network) {
		h.log.Warn("refused to connect network types", "talkgroup", talkgroup,
			"network", g.network, "member", m.Name, "memberNetworks", m.Networks)
		return ErrNetwork
	}
	g.members[m.ID] = m
	m.Sink.FloorChanged(talkgroup, g.floor)
	return nil
}

// Leave removes a member and ends its turn.
func (h *Hub) Leave(talkgroup, member string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok {
		delete(g.members, member)
		if g.floor.Spurt != 0 && g.floor.Member == member {
			h.setFloor(talkgroup, g, Floor{})
		}
	}
}

// Talk gives the member the floor, or keeps it. Users call it when they press
// PTT.
func (h *Hub) Talk(talkgroup, member string) (spurt uint64, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.talk(talkgroup, member)
}

func (h *Hub) talk(talkgroup, member string) (uint64, error) {
	g, ok := h.groups[talkgroup]
	if !ok {
		return 0, ErrUnknown
	}
	m, ok := g.members[member]
	if !ok || !m.CanTalk {
		return 0, ErrNotAllowed
	}
	now := h.now()
	if g.floor.Spurt != 0 {
		if g.floor.Member == member {
			g.heard = now
			return g.floor.Spurt, nil
		}
		if m.Kind <= g.floor.Kind || m.Kind == KindParrot {
			return 0, ErrBusy
		}
	}
	h.spurt++
	g.heard = now
	h.setFloor(talkgroup, g, Floor{Spurt: h.spurt, Member: member, Name: m.Name, Kind: m.Kind, Since: now})
	return h.spurt, nil
}

// Beat keeps a user's turn alive. It never starts one.
func (h *Hub) Beat(talkgroup, member string, spurt uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok && g.floor.Spurt == spurt && g.floor.Member == member {
		g.heard = h.now()
	}
}

// Release ends the member's turn at once.
func (h *Hub) Release(talkgroup, member string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok && g.floor.Spurt != 0 && g.floor.Member == member {
		h.setFloor(talkgroup, g, Floor{})
	}
}

// Cancel ends a talk spurt, for example when a radio's time-out timer cut it.
func (h *Hub) Cancel(talkgroup string, spurt uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok && spurt != 0 && g.floor.Spurt == spurt {
		if g.floor.Kind == KindRadio {
			g.cut[g.floor.Member] = h.now()
		}
		h.setFloor(talkgroup, g, Floor{})
	}
}

// Audio passes a packet from the talking member to everyone else. A radio takes
// the floor by sending audio, because it sends only while its squelch is open.
func (h *Hub) Audio(talkgroup, member string, opus []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	g, ok := h.groups[talkgroup]
	if !ok {
		return
	}
	m, ok := g.members[member]
	if !ok {
		return
	}
	if m.Kind == KindRadio {
		if last, ok := g.cut[member]; ok {
			now := h.now()
			if now.Sub(last) <= radioHang {
				g.cut[member] = now
				return
			}
			delete(g.cut, member)
		}
		if _, err := h.talk(talkgroup, member); err != nil {
			return
		}
	}
	if g.floor.Spurt == 0 || g.floor.Member != member {
		return
	}
	for id, other := range g.members {
		if id == member {
			continue
		}
		// Checked again here on purpose, so that a mistake in the
		// configuration code cannot leak audio between network types.
		if !slices.Contains(other.Networks, g.network) || !slices.Contains(m.Networks, g.network) {
			h.log.Error("dropped audio between network types", "talkgroup", talkgroup, "from", m.Name, "to", other.Name)
			continue
		}
		other.Sink.Audio(talkgroup, g.floor.Spurt, opus)
	}
}

// Expire ends turns whose heartbeats or audio stopped, or that lasted too long.
func (h *Hub) Expire() {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	for id, g := range h.groups {
		if g.floor.Spurt == 0 {
			continue
		}
		limit := userSilence
		if g.floor.Kind == KindRadio {
			limit = radioHang
		}
		tooLong := g.floor.Kind == KindUser && now.Sub(g.floor.Since) > MaxTalk
		if now.Sub(g.heard) > limit || tooLong {
			h.setFloor(id, g, Floor{})
		}
	}
}

func (h *Hub) setFloor(id string, g *group, f Floor) {
	if f.Spurt != 0 {
		h.log.Info("talk started", "talkgroup", id, "talker", f.Name, "spurt", f.Spurt)
	} else {
		h.log.Info("talk ended", "talkgroup", id, "talker", g.floor.Name, "spurt", g.floor.Spurt)
	}
	g.floor = f
	for _, m := range g.members {
		m.Sink.FloorChanged(id, f)
	}
}
