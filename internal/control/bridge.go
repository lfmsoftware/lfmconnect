// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// controlLink is the connection to one other control node. It is a member of
// every talkgroup in the hub, and hears what happens there like a dispatcher.
//
// Whoever talks on the other side is also a member of the hub, with the link as
// its Via. The hub then treats all talkers alike, wherever they are.
//
// The main control node decides who talks. A control node that is not the main
// one lets its own talker start at once, so that nobody waits for the main one,
// and stops them if the main one answers that somebody else has the floor.
type controlLink struct {
	s      *Server
	name   string // the other control node
	toMain bool   // this side is not the main control node
	conn   *websocket.Conn
	cancel context.CancelCauseFunc

	wake   chan struct{}            // something may have to be told
	out    chan link.ClusterMessage // one-time messages
	beat   chan struct{}
	speech chan []byte

	// Only one goroutine at a time uses these: the number of the newest change
	// that the other side has, whether it knows that nothing is newer, and a
	// whole log on its way here.
	sent    uint64
	told    bool
	newRoot []byte
	newLog  [][]byte

	joinMu sync.Mutex // held while members of the hub change
	joined map[string]bool
	gone   bool

	// The hub calls the link while it holds its own lock, so the hub must not
	// be called with mu held.
	mu       sync.Mutex
	up       bool // messages arrive in time in both directions
	n, ack   uint64
	sentAt   map[uint64]time.Time
	floors   map[string]core.Floor
	claims   map[string]claim
	remote   map[string]remoteTurn
	presence link.Presence
}

// claim is a talk spurt of this side, and the first Live message that had it.
type claim struct{ spurt, n uint64 }

// remoteTurn is a talk spurt of the other side.
type remoteTurn struct {
	spurt  uint64 // the number on the other side
	member string
	mine   uint64 // the number in this hub, or 0 if the talker did not get the floor
}

func newControlLink(s *Server, name string, toMain bool, conn *websocket.Conn, cancel context.CancelCauseFunc) *controlLink {
	return &controlLink{
		s: s, name: name, toMain: toMain, conn: conn, cancel: cancel,
		wake: make(chan struct{}, 1), out: make(chan link.ClusterMessage, 64),
		beat: make(chan struct{}, 1), speech: make(chan []byte, 200),
		joined: map[string]bool{}, sentAt: map[uint64]time.Time{}, floors: map[string]core.Floor{},
		claims: map[string]claim{}, remote: map[string]remoteTurn{},
	}
}

func (l *controlLink) id() string { return "link:" + l.name }

// silent is a member that only talks. What it would hear goes to its own control
// node over the link.
type silent struct{}

func (silent) FloorChanged(string, core.Floor) {}
func (silent) Audio(string, uint64, []byte)    {}
func (silent) RadioMuted(string, string, bool) {}

// global puts the name of the control node in front of the ID of a member, so
// that it means the same on every control node.
func (s *Server) global(member string) string {
	if member == "" || member[0] == '@' {
		return member
	}
	return "@" + s.cfg.Name + ":" + member
}

// origin splits the ID that global made.
func origin(member string) (node, local string) {
	if rest, ok := strings.CutPrefix(member, "@"); ok {
		node, local, _ = strings.Cut(rest, ":")
		return node, local
	}
	return "", member
}

// joinTalkgroups makes the link a member of every talkgroup, and forgets those
// that have been deleted.
func (l *controlLink) joinTalkgroups(st *store.State) {
	l.joinMu.Lock()
	defer l.joinMu.Unlock()
	if l.gone {
		return
	}
	for id := range l.joined {
		if _, ok := st.Talkgroups[id]; !ok {
			delete(l.joined, id)
			l.mu.Lock()
			delete(l.floors, id)
			delete(l.claims, id)
			delete(l.remote, id)
			l.mu.Unlock()
		}
	}
	for _, tg := range st.Talkgroups {
		if l.joined[tg.ID] {
			continue
		}
		err := l.s.hub.Join(tg.ID, core.Member{
			ID: l.id(), Name: l.name, Kind: core.KindRadio, Networks: []string{tg.Network}, Sink: l,
		})
		if err != nil {
			l.s.log.Error("could not share a talkgroup with a control node", "talkgroup", tg.Name, "error", err)
			continue
		}
		l.joined[tg.ID] = true
	}
}

// leave ends everything that came over the link.
func (l *controlLink) leave() {
	l.joinMu.Lock()
	defer l.joinMu.Unlock()
	l.gone = true
	l.mu.Lock()
	l.up = false
	remote := l.remote
	l.remote = map[string]remoteTurn{}
	l.mu.Unlock()
	for tg, r := range remote {
		l.s.hub.Leave(tg, r.member)
	}
	for tg := range l.joined {
		l.s.hub.Leave(tg, l.id())
	}
}

func (l *controlLink) isUp() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.up
}

// FloorChanged implements core.Sink.
func (l *controlLink) FloorChanged(talkgroup string, f core.Floor) {
	l.mu.Lock()
	l.floors[talkgroup] = f
	l.mu.Unlock()
	poke(l.beat)
}

// Audio implements core.Sink.
func (l *controlLink) Audio(talkgroup string, spurt uint64, opus []byte) {
	select {
	case l.speech <- link.EncodeSpeech(talkgroup, spurt, bytes.Clone(opus)):
	default: // the link is stuck; late audio would be useless
	}
}

// RadioMuted implements core.Sink.
func (l *controlLink) RadioMuted(string, string, bool) { poke(l.wake) }

func poke(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// nextLive tells the other side who talks.
func (l *controlLink) nextLive() link.Live {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n++
	l.sentAt[l.n] = now
	for n, at := range l.sentAt {
		if now.Sub(at) > link.MaxAge {
			delete(l.sentAt, n)
		}
	}
	m := link.Live{N: l.n, Ack: l.ack}
	if !l.up {
		return m
	}
	for tg, f := range l.floors {
		if f.Spurt == 0 || l.toMain && f.Via != "" {
			continue // the main control node gets only what begins here
		}
		if l.claims[tg].spurt != f.Spurt {
			l.claims[tg] = claim{f.Spurt, l.n}
		}
		t := link.Turn{Talkgroup: tg, Spurt: f.Spurt, Member: l.s.global(f.Member)}
		if f.Limit > 0 {
			t.Left = max(1, (f.Limit - now.Sub(f.Since)).Milliseconds())
		}
		m.Turns = append(m.Turns, t)
	}
	return m
}

// heard follows a Live message.
func (l *controlLink) heard(m link.Live) {
	l.mu.Lock()
	at, ok := l.sentAt[m.Ack]
	fresh := ok && time.Since(at) <= link.MaxAge
	first := fresh && !l.up
	if first {
		l.up = true
	}
	l.mu.Unlock()
	if first {
		l.s.log.Info("control nodes connected", "controlNode", l.name)
		l.s.refreshNow() // a parrot may have to go
		l.s.nudgeBrowsers()
	}
	if fresh {
		turns := map[string]link.Turn{}
		for _, t := range m.Turns {
			turns[t.Talkgroup] = t
		}
		if l.toMain {
			l.obey(turns, m.Ack)
		} else {
			l.decide(turns)
		}
	}
	// The answer means that the message has been followed.
	l.mu.Lock()
	l.ack = max(l.ack, m.N)
	l.mu.Unlock()
}

// decide is the main control node's side. A new turn gets the floor by the same
// rules as one that begins here. A turn that has lost it does not get it back.
func (l *controlLink) decide(turns map[string]link.Turn) {
	l.mu.Lock()
	before := make(map[string]remoteTurn, len(l.remote))
	for tg, r := range l.remote {
		before[tg] = r
	}
	l.mu.Unlock()
	for tg, r := range before {
		if t, ok := turns[tg]; !ok || t.Spurt != r.spurt {
			l.forget(tg, r)
		}
	}
	for tg, t := range turns {
		if r, ok := before[tg]; ok && t.Spurt == r.spurt {
			l.s.hub.Beat(tg, r.member, r.mine)
			continue
		}
		node, _ := origin(t.Member)
		m, limit, ok := l.s.remoteMember(t)
		if node != l.name || !ok {
			continue // may be a user whose rights have just been removed
		}
		m.Via = l.id()
		r := remoteTurn{spurt: t.Spurt, member: m.ID}
		if l.s.hub.Join(tg, m) != nil {
			continue
		}
		r.mine, _ = l.s.hub.Talk(tg, m.ID, limit) // 0 if refused
		l.remember(tg, r)
	}
}

// obey is the side of the other control nodes.
func (l *controlLink) obey(turns map[string]link.Turn, ack uint64) {
	type now struct {
		floor   core.Floor
		claimed bool // the main control node knows the turn that began here
		remote  remoteTurn
	}
	l.mu.Lock()
	state := map[string]now{}
	for tg, f := range l.floors {
		c := l.claims[tg]
		state[tg] = now{f, f.Spurt != 0 && f.Via == "" && c.spurt == f.Spurt && ack >= c.n, l.remote[tg]}
	}
	l.mu.Unlock()
	for tg, x := range state {
		t, talks := turns[tg]
		node, _ := origin(t.Member)
		switch {
		case !talks && x.floor.Via != "":
			l.forget(tg, x.remote)
		case !talks && x.claimed:
			l.s.hub.End(tg, x.floor.Spurt)
		case !talks, node == l.s.cfg.Name:
			// Nobody talks, or the main control node has accepted our talker.
		case x.floor.Spurt != 0 && x.floor.Via == "" && !x.claimed:
			// The main control node has not heard of our talker yet.
		case x.remote.spurt == t.Spurt && x.remote.mine == x.floor.Spurt:
			l.s.hub.Beat(tg, x.remote.member, x.remote.mine)
		default:
			m, limit, ok := l.s.remoteMember(t)
			if !ok {
				continue
			}
			m.Via = l.id()
			over := x.floor.Spurt
			if x.remote.member != "" {
				l.forget(tg, x.remote)
				if x.floor.Via != "" {
					over = 0
				}
			}
			if l.s.hub.Join(tg, m) != nil {
				continue
			}
			if spurt, err := l.s.hub.Take(tg, m.ID, limit, over); err == nil {
				l.remember(tg, remoteTurn{t.Spurt, m.ID, spurt})
			}
		}
	}
}

func (l *controlLink) remember(tg string, r remoteTurn) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.remote[tg] = r
}

func (l *controlLink) forget(tg string, r remoteTurn) {
	l.mu.Lock()
	delete(l.remote, tg)
	l.mu.Unlock()
	if r.member != "" {
		l.s.hub.Leave(tg, r.member)
	}
}

// heardSpeech passes on 20 ms of speech from the other side.
func (l *controlLink) heardSpeech(b []byte) {
	tg, spurt, opus, err := link.DecodeSpeech(b)
	if err != nil {
		return
	}
	l.mu.Lock()
	r := l.remote[tg]
	l.mu.Unlock()
	if r.member != "" && r.spurt == spurt {
		l.s.hub.Audio(tg, r.member, opus)
	}
}

// remoteLimit is how much longer than the limit a radio's turn may last here.
// Its own control node ends it first.
const remoteLimit = 2 * time.Second

// remoteMember describes a talker on another control node. Rights and network
// types come from the configuration of this control node, never from the message.
func (s *Server) remoteMember(t link.Turn) (core.Member, time.Duration, bool) {
	st := s.store.State()
	tg, ok := st.Talkgroups[t.Talkgroup]
	if !ok {
		return core.Member{}, 0, false
	}
	limit := time.Duration(st.TalkLimit(tg.ID))*time.Second + remoteLimit
	m := core.Member{ID: t.Member, Sink: silent{}, CanTalk: true}
	_, local := origin(t.Member)
	kind, rest, _ := strings.Cut(local, ":")
	switch {
	case kind == "user":
		id, _, _ := strings.Cut(rest, ":")
		u, ok := st.Users[id]
		if !ok || u.Disabled || !st.Can(id, store.RightTalk, tg.ID) {
			return m, 0, false
		}
		m.Kind, m.Name, m.Networks = core.KindUser, displayName(u, tg.Network), u.Networks
		if left := time.Duration(t.Left) * time.Millisecond; left > 0 {
			limit = min(limit, left)
		}
	case kind == "radio":
		r, ok := st.Radios[rest]
		if !ok || r.Talkgroup != tg.ID {
			return m, 0, false
		}
		m.Kind, m.Name, m.Networks = core.KindRadio, r.Name, []string{r.Network}
	case local == parrotID && tg.Parrot:
		m.Kind, m.Name, m.Networks = core.KindParrot, parrotName, []string{tg.Network}
	default:
		return m, 0, false
	}
	return m, limit, true
}

func (l *controlLink) send(ctx context.Context, m link.ClusterMessage) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return l.sendBytes(ctx, websocket.MessageText, b)
}

func (l *controlLink) sendBytes(ctx context.Context, kind websocket.MessageType, b []byte) error {
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	return l.conn.Write(ctx, kind, b)
}

// writeLive sends turns and speech.
func (l *controlLink) writeLive(ctx context.Context) error {
	live := func() error {
		m := l.nextLive()
		return l.send(ctx, link.ClusterMessage{Live: &m})
	}
	ticker := time.NewTicker(link.BeatInterval)
	defer ticker.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.beat:
			err = live()
		case <-ticker.C:
			err = live()
		case b := <-l.speech:
			// A new turn first, so that its first syllable is not dropped.
			select {
			case <-l.beat:
				err = live()
			default:
			}
			if err == nil {
				err = l.sendBytes(ctx, websocket.MessageBinary, b)
			}
		}
		if err != nil {
			return err
		}
	}
}
