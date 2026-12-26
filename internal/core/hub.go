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
	// MaxTalk is the longest turn that a user can ever have. Talk usually gets
	// a shorter limit. Radio nodes also have their own timer.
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
	// Limit is how long the turn may last. 0 means that it has no limit here.
	Limit time.Duration
	// Via is the talker's Member.Via.
	Via string
}

// Sink receives what happens in a talkgroup. The hub calls it while holding its
// lock, so implementations must return at once and must not call the hub.
type Sink interface {
	FloorChanged(talkgroup string, f Floor)
	// Audio brings 20 ms of speech, or an empty opus in place of a packet that
	// was lost on the way here.
	Audio(talkgroup string, spurt uint64, opus []byte)
	// RadioMuted tells that a radio received for too long and is not heard, or
	// that its channel has cleared and it is heard again.
	RadioMuted(talkgroup, member string, muted bool)
}

// Member is one participant in a talkgroup.
type Member struct {
	ID       string
	Name     string
	Kind     Kind
	Networks []string
	CanTalk  bool
	Sink     Sink
	// Via is the ID of the member that links to another control node, if this
	// member is connected there. That link does not get the member's audio back.
	// The other control node follows the member's squelch and time limits, so a
	// radio there takes the floor only with Talk or Take.
	Via string
}

type group struct {
	network string
	members map[string]Member
	floor   Floor
	heard   time.Time
	limit   time.Duration // how long a radio may receive without a pause
	// receiving holds the radios whose squelch is open.
	receiving map[string]*reception
}

// reception is the traffic that a radio receives without a pause, whether or
// not it has the floor. A muted radio must pause before it is heard again, or a
// stuck squelch would block the talkgroup and key other transmitters.
type reception struct {
	since, last time.Time
	muted       bool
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

// SetTalkgroup creates or changes a talkgroup. Its network type cannot change.
// A radio that receives for longer than limit is muted until its channel
// clears; 0 means MaxTalk.
func (h *Hub) SetTalkgroup(id, network string, limit time.Duration) error {
	if limit <= 0 || limit > MaxTalk {
		limit = MaxTalk
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[id]; ok {
		if g.network != network {
			return ErrNetwork
		}
		g.limit = limit
		return nil
	}
	h.groups[id] = &group{network: network, limit: limit, members: map[string]Member{}, receiving: map[string]*reception{}}
	return nil
}

// KeepTalkgroups removes every talkgroup for which keep is false, and ends the
// turn in it.
func (h *Hub) KeepTalkgroups(keep func(id string) bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, g := range h.groups {
		if keep(id) {
			continue
		}
		if g.floor.Spurt != 0 {
			h.setFloor(id, g, Floor{})
		}
		delete(h.groups, id)
	}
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
	for radio, r := range g.receiving {
		if r.muted {
			m.Sink.RadioMuted(talkgroup, radio, true)
		}
	}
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
// PTT. The turn ends after limit, whatever the member does. A user's turn never
// lasts longer than MaxTalk, which is also what a limit of 0 gives.
func (h *Hub) Talk(talkgroup, member string, limit time.Duration) (spurt uint64, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.talk(talkgroup, member, limit, false)
}

// Take is like Talk, but interrupts anyone. It is for a turn that the main
// control node has decided about. It does nothing if the talk spurt that it is
// to end, or 0 for a free talkgroup, is no longer the current one.
func (h *Hub) Take(talkgroup, member string, limit time.Duration, over uint64) (spurt uint64, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok && g.floor.Spurt != over {
		return 0, ErrBusy
	}
	return h.talk(talkgroup, member, limit, true)
}

// End ends a talk spurt that the main control node has not accepted, or has
// ended. Unlike Cancel, it does not mute a radio.
func (h *Hub) End(talkgroup string, spurt uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g, ok := h.groups[talkgroup]; ok && spurt != 0 && g.floor.Spurt == spurt {
		h.setFloor(talkgroup, g, Floor{})
	}
}

func (h *Hub) talk(talkgroup, member string, limit time.Duration, take bool) (uint64, error) {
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
		if !take && (m.Kind <= g.floor.Kind || m.Kind == KindParrot) {
			return 0, ErrBusy
		}
	}
	if m.Kind == KindUser && (limit <= 0 || limit > MaxTalk) {
		limit = MaxTalk
	}
	h.spurt++
	g.heard = now
	h.setFloor(talkgroup, g, Floor{Spurt: h.spurt, Member: member, Name: m.Name, Kind: m.Kind, Since: now, Limit: limit, Via: m.Via})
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
		if r := g.receiving[g.floor.Member]; r != nil {
			h.mute(talkgroup, g, g.floor.Member, r)
		} else {
			h.setFloor(talkgroup, g, Floor{})
		}
	}
}

// mute keeps a radio off the talkgroup until its channel clears.
func (h *Hub) mute(talkgroup string, g *group, member string, r *reception) {
	r.muted = true
	if g.floor.Spurt != 0 && g.floor.Member == member {
		h.setFloor(talkgroup, g, Floor{})
	}
	h.log.Warn("radio muted, because it received for too long", "talkgroup", talkgroup, "radio", member)
	for _, m := range g.members {
		m.Sink.RadioMuted(talkgroup, member, true)
	}
}

// receive notes that a radio receives, and reports whether it may be heard.
func (h *Hub) receive(talkgroup string, g *group, member string) bool {
	now := h.now()
	r := g.receiving[member]
	if r != nil && now.Sub(r.last) > radioHang {
		h.cleared(talkgroup, g, member, r)
		r = nil
	}
	if r == nil {
		r = &reception{since: now}
		g.receiving[member] = r
	}
	r.last = now
	if !r.muted && now.Sub(r.since) > g.limit {
		h.mute(talkgroup, g, member, r)
	}
	return !r.muted
}

// cleared forgets a radio whose channel has cleared.
func (h *Hub) cleared(talkgroup string, g *group, member string, r *reception) {
	delete(g.receiving, member)
	if !r.muted {
		return
	}
	for _, m := range g.members {
		m.Sink.RadioMuted(talkgroup, member, false)
	}
}

// Audio passes a packet from the talking member to everyone else. A radio takes
// the floor by sending audio, because it sends only while its squelch is open.
// An empty packet stands for one that was lost on the way.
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
	if m.Kind == KindRadio && m.Via == "" {
		if !h.receive(talkgroup, g, member) {
			return
		}
		if _, err := h.talk(talkgroup, member, 0, false); err != nil {
			return
		}
	}
	if g.floor.Spurt == 0 || g.floor.Member != member {
		return
	}
	for id, other := range g.members {
		if id == member || id == m.Via {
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

// Expire ends turns whose heartbeats or audio stopped, or that lasted too long,
// and lets a muted radio back when its channel has cleared.
func (h *Hub) Expire() {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	for id, g := range h.groups {
		for member, r := range g.receiving {
			if now.Sub(r.last) > radioHang {
				h.cleared(id, g, member, r)
			}
		}
		if g.floor.Spurt == 0 {
			continue
		}
		limit := userSilence
		if g.floor.Kind == KindRadio && g.floor.Via == "" {
			limit = radioHang
		}
		tooLong := g.floor.Limit > 0 && now.Sub(g.floor.Since) > g.floor.Limit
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
