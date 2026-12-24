// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import (
	"context"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// Speech and heartbeats also travel over UDP, where a lost packet does not hold
// back the ones after it. The WebSocket stays open beside it. It carries
// everything else, and also the speech when UDP does not get through.
//
// The radio node always sends the first packet, from any port, so it can be
// behind address translation (NAT) without any settings there. The control node
// answers to wherever the newest genuine packet came from, so a translated
// address may change in the middle of a call.
//
// The keys are made by the control node for each connection and sent over the
// WebSocket, where TLS has already shown both ends who the other one is.

// PacketMark is the first byte of a Packet, sealed or not. WebRTC, which shares
// the control node's UDP port, never uses it (RFC 7983), and neither does the
// first byte of a message made by EncodeAudio.
const PacketMark = 12

const (
	// PathTimeout is the silence after which speech goes over the WebSocket.
	PathTimeout = time.Second
	// maxDatagram fits in one packet on any connection.
	maxDatagram = 1200
	sealedStart = 1 + 8 + 8 // mark, path ID, counter
	// copyAfter is how many packets later speech is sent once more. Two in a
	// row can then be lost without harm.
	copyAfter = 2
)

// Media tells a radio node how to use UDP. The address is the one that the
// WebSocket goes to.
type Media struct {
	Port int    `json:"port"`
	ID   []byte `json:"id"`
	// ToControl and ToNode are the keys, one for each direction.
	ToControl []byte `json:"toControl"`
	ToNode    []byte `json:"toNode"`
}

// NewMedia makes keys for one connection.
func NewMedia(port int) *Media {
	random := func(n int) []byte {
		b := make([]byte, n)
		_, _ = rand.Read(b) // never fails
		return b
	}
	return &Media{Port: port, ID: random(8), ToControl: random(chacha20poly1305.KeySize), ToNode: random(chacha20poly1305.KeySize)}
}

// Packet is what one UDP packet holds.
type Packet struct {
	// Tick is a new tick from the radio node, or the newest one that the
	// control node has seen.
	Tick uint64
	// Beat numbers what the control node wants. It is 0 from a radio node.
	Beat uint64
	// Spurt is what to transmit, as in Beat. From a radio node it numbers the
	// calls that the radio receives, and is used only with Audio.
	Spurt uint64
	Audio *Audio

	hears bool // the sender gets our packets
}

// Audio is 20 ms of speech, and a copy of earlier speech in case that was lost.
type Audio struct {
	Seq     uint32 // from 0 in each spurt
	Opus    []byte
	Earlier []byte // packet Seq-copyAfter, or empty
}

const (
	flagHears = 1 << iota
	flagAudio
)

// Encode packs a packet for the WebSocket, which encrypts it.
func (p *Packet) Encode() []byte { return p.append([]byte{PacketMark}) }

func (p *Packet) append(b []byte) []byte {
	var flags byte
	if p.hears {
		flags |= flagHears
	}
	if p.Audio != nil {
		flags |= flagAudio
	}
	b = append(b, flags)
	for _, v := range []uint64{p.Tick, p.Beat, p.Spurt} {
		b = binary.AppendUvarint(b, v)
	}
	if a := p.Audio; a != nil {
		b = binary.AppendUvarint(b, uint64(a.Seq))
		b = binary.AppendUvarint(b, uint64(len(a.Opus)))
		b = append(append(b, a.Opus...), a.Earlier...)
	}
	return b
}

var errPacket = errors.New("damaged packet")

// DecodePacket unpacks a packet made by Encode.
func DecodePacket(b []byte) (Packet, error) {
	if len(b) < 2 || b[0] != PacketMark {
		return Packet{}, errPacket
	}
	flags := b[1]
	b = b[2:]
	ok := true
	number := func() uint64 {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			ok = false
			return 0
		}
		b = b[n:]
		return v
	}
	p := Packet{hears: flags&flagHears != 0, Tick: number(), Beat: number(), Spurt: number()}
	if flags&flagAudio != 0 {
		seq, size := number(), number()
		if !ok || seq > 1<<32-1 || size == 0 || size > uint64(len(b)) {
			return Packet{}, errPacket
		}
		p.Audio = &Audio{Seq: uint32(seq), Opus: b[:size:size], Earlier: b[size:]}
	}
	if !ok {
		return Packet{}, errPacket
	}
	return p, nil
}

// Path is one end of the UDP connection of a radio. It encrypts packets, refuses
// false and repeated ones, and knows whether packets get through.
type Path struct {
	id         []byte
	send, recv cipher.AEAD
	now        func() time.Time

	mu      sync.Mutex
	sent    uint64 // counter of the last packet sent
	newest  uint64 // highest counter received
	seen    uint64 // bit n is set when packet newest-n has come
	heard   time.Time
	isHeard bool // the other end gets our packets
}

// NewPath makes one end from m.
func NewPath(m *Media, control bool) (*Path, error) {
	if len(m.ID) != 8 {
		return nil, errors.New("the UDP connection has no usable ID")
	}
	out, in := m.ToControl, m.ToNode
	if control {
		out, in = in, out
	}
	p := &Path{id: m.ID, now: time.Now}
	var err error
	if p.send, err = chacha20poly1305.New(out); err != nil {
		return nil, err
	}
	if p.recv, err = chacha20poly1305.New(in); err != nil {
		return nil, err
	}
	return p, nil
}

// PathID returns the ID of the path that a sealed packet belongs to.
func PathID(b []byte) (id [8]byte, ok bool) {
	if len(b) < sealedStart || b[0] != PacketMark {
		return id, false
	}
	copy(id[:], b[1:])
	return id, true
}

// nonce holds the counter. A counter is never used twice with the same key.
func nonce(sealed []byte) []byte {
	return append(make([]byte, 4, chacha20poly1305.NonceSize), sealed[9:sealedStart]...)
}

// Seal encrypts a packet. It returns nil if the packet is too large for UDP.
func (p *Path) Seal(k Packet) []byte {
	p.mu.Lock()
	k.hears = p.hears()
	p.sent++
	head := binary.BigEndian.AppendUint64(append([]byte{PacketMark}, p.id...), p.sent)
	p.mu.Unlock()
	body := k.append(nil)
	if a := k.Audio; a != nil && len(body) > maxDatagram && len(a.Earlier) > 0 {
		k.Audio = &Audio{Seq: a.Seq, Opus: a.Opus}
		body = k.append(nil)
	}
	if len(body) > maxDatagram {
		return nil
	}
	return p.send.Seal(head, nonce(head), body, head)
}

// Open decrypts a packet. newest is false for a packet that was overtaken by a
// later one, so its sender's address may be out of date.
func (p *Path) Open(b []byte) (k Packet, newest bool, err error) {
	if len(b) < sealedStart || string(b[1:9]) != string(p.id) {
		return k, false, errPacket
	}
	head := b[:sealedStart]
	body, err := p.recv.Open([]byte{PacketMark}, nonce(head), b[sealedStart:], head)
	if err != nil {
		return k, false, err
	}
	counter := binary.BigEndian.Uint64(head[9:])
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case counter > p.newest:
		p.seen = p.seen<<(counter-p.newest) | 1
		p.newest = counter
		newest = true
	case p.newest-counter >= 64 || p.seen&(1<<(p.newest-counter)) != 0:
		return k, false, errors.New("repeated packet")
	default:
		p.seen |= 1 << (p.newest - counter)
	}
	if k, err = DecodePacket(body); err != nil {
		return k, false, err
	}
	p.heard = p.now()
	if newest {
		p.isHeard = k.hears
	}
	return k, newest, nil
}

func (p *Path) hears() bool { return p.now().Sub(p.heard) < PathTimeout }

// Up reports whether packets get through in both directions.
func (p *Path) Up() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hears() && p.isHeard
}

// Heard returns when the last genuine packet came. It is zero before the first.
func (p *Path) Heard() time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.heard
}

// Framer numbers the speech of each spurt and adds the copies.
type Framer struct {
	spurt uint64
	seq   uint32
	last  [copyAfter][]byte
}

// Next returns the next 20 ms of a spurt. opus must not be changed afterwards.
// If it is empty, a packet is missing, and the result is nil.
func (f *Framer) Next(spurt uint64, opus []byte) *Audio {
	if spurt != f.spurt {
		*f = Framer{spurt: spurt}
	}
	a := &Audio{Seq: f.seq, Opus: opus, Earlier: f.last[0]}
	copy(f.last[:], f.last[1:])
	f.last[copyAfter-1] = opus
	f.seq++
	if len(opus) == 0 {
		return nil
	}
	return a
}

const (
	// sortWait is how long missing speech is waited for. Its copy comes 40 ms
	// after it, which is 20 ms after the gap is noticed.
	sortWait = 45 * time.Millisecond
	// maxLost is how many missing packets in a row are reported. After a
	// longer gap it is better to go on at once.
	maxLost = 3
	maxHeld = 64
)

// Sorter puts speech in order, fills gaps from the copies and gives up on what
// does not come. Without losses it adds no delay.
type Sorter struct {
	started bool
	spurt   uint64
	next    uint32
	held    map[uint32][]byte
	since   time.Time // when the present gap was noticed
	lost    uint32    // still to be reported
}

// Push adds what came. A new spurt drops what is left of the one before.
func (s *Sorter) Push(spurt uint64, a *Audio) {
	if !s.started || spurt != s.spurt {
		*s = Sorter{started: true, spurt: spurt, held: map[uint32][]byte{}}
	}
	s.hold(a.Seq, a.Opus)
	if a.Seq >= copyAfter {
		s.hold(a.Seq-copyAfter, a.Earlier)
	}
}

func (s *Sorter) hold(seq uint32, opus []byte) {
	if len(opus) > 0 && seq >= s.next && len(s.held) < maxHeld {
		s.held[seq] = opus
	}
}

// Pop returns the next 20 ms, or false if there is nothing to play yet. The
// result is nil in place of speech that was lost.
func (s *Sorter) Pop(now time.Time) (opus []byte, ok bool) {
	if s.lost > 0 {
		s.lost--
		return nil, true
	}
	if opus, ok = s.held[s.next]; ok {
		delete(s.held, s.next)
		s.next++
		s.since = time.Time{}
		return opus, true
	}
	if len(s.held) == 0 {
		return nil, false
	}
	if s.since.IsZero() {
		s.since = now
	}
	if now.Sub(s.since) < sortWait {
		return nil, false
	}
	first := uint32(1<<32 - 1)
	for seq := range s.held {
		first = min(first, seq)
	}
	s.lost = min(first-s.next, maxLost) - 1
	s.next, s.since = first, time.Time{}
	return nil, true
}

// Waiting reports whether Pop must be called again soon although nothing comes.
func (s *Sorter) Waiting() bool { return len(s.held) > 0 }

// Watchdog notices a WebSocket that has gone silent. After an interruption, TCP
// can need several seconds more than UDP to come back. Closing the link then
// would cut a call that UDP already carries again.
type Watchdog struct{ last atomic.Int64 }

const (
	// DeadBesideUDP is the silence after which a WebSocket is closed although
	// UDP works.
	DeadBesideUDP = 15 * time.Second
	watchInterval = 250 * time.Millisecond
)

// Heard notes that a message came.
func (w *Watchdog) Heard() { w.last.Store(time.Now().UnixNano()) }

// Run returns when the WebSocket has been silent for too long. up reports
// whether UDP works.
func (w *Watchdog) Run(ctx context.Context, up func() bool) error {
	w.Heard()
	t := time.NewTicker(watchInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
		silent := time.Since(time.Unix(0, w.last.Load()))
		if silent > DeadBesideUDP || silent > DeadAfter && !up() {
			return errors.New("the other end has gone silent")
		}
	}
}
