// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package phone

import (
	"encoding/binary"
	"sync"
	"time"

	"github.com/pion/opus"
	"github.com/pion/rtp"
)

const (
	sampleRate   = 48000
	frameSamples = sampleRate / 50
	frameTime    = 20 * time.Millisecond
	// maxPacketSamples is the longest Opus packet, 120 ms.
	maxPacketSamples = frameSamples * 6

	// Packets kept waiting before playing starts, to even out the network.
	minDepth = 3
	maxDepth = 12
	// spare is how many packets above the depth are kept before the player
	// skips ahead to stay close to real time.
	spare = 5
	// maxConceal is how many missing packets in a row are covered up.
	maxConceal = 2
	// quietFrames of silence are played before the loudspeaker is stopped.
	quietFrames = 25
)

// mixer plays all talkgroups together.
type mixer struct {
	mu      sync.Mutex
	players map[string]*player
	volume  map[string]int
	muted   bool
	quiet   int
	arrived chan struct{}
}

func newMixer() *mixer {
	return &mixer{players: map[string]*player{}, volume: map[string]int{}, quiet: quietFrames, arrived: make(chan struct{}, 1)}
}

func (m *mixer) push(talkgroup string, p *rtp.Packet) {
	if len(p.Payload) == 0 {
		return
	}
	m.mu.Lock()
	if v, ok := m.volume[talkgroup]; ok && v == 0 {
		m.mu.Unlock()
		return // nobody hears it, so other apps need not pause for it
	}
	pl := m.players[talkgroup]
	if pl == nil {
		pl = newPlayer()
		m.players[talkgroup] = pl
	}
	pl.push(p, time.Now())
	m.mu.Unlock()
	select {
	case m.arrived <- struct{}{}:
	default:
	}
}

func (m *mixer) wait(d time.Duration) bool {
	timeout := time.NewTimer(d)
	defer timeout.Stop()
	for {
		m.mu.Lock()
		ready := false
		for _, p := range m.players {
			ready = ready || len(p.waiting) > 0
		}
		if ready {
			m.quiet = 0
		}
		m.mu.Unlock()
		if ready {
			return true
		}
		select {
		case <-m.arrived:
		case <-timeout.C:
			return false
		}
	}
}

// read returns nil after a while of silence.
func (m *mixer) read() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	var sum [frameSamples]int32
	heard := false
	for id, p := range m.players {
		frame := p.next(time.Now())
		if frame == nil {
			heard = heard || len(p.waiting) > 0
			continue
		}
		heard = true
		volume, ok := m.volume[id]
		if !ok {
			volume = 100
		}
		for i, v := range frame {
			sum[i] += int32(v) * int32(volume) / 100 //nolint:gosec // 0 to 100
		}
	}
	if heard {
		m.quiet = 0
	} else if m.quiet++; m.quiet > quietFrames {
		return nil
	}
	out := make([]byte, frameSamples*2)
	if m.muted {
		return out
	}
	for i, v := range sum {
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(max(-32768, min(32767, v))))) //nolint:gosec // limited
	}
	return out
}

func (m *mixer) setVolume(talkgroup string, percent int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.volume[talkgroup] = max(0, min(100, percent))
}

// mute silences the loudspeaker while the user talks, so that the microphone
// does not pick it up.
func (m *mixer) mute(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.muted = on
}

func (m *mixer) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(m.players)
}

// player puts one talkgroup's packets in order and evens out their timing.
type player struct {
	dec       opus.Decoder
	waiting   map[uint16]*rtp.Packet
	seq       uint16 // the next packet to play
	depth     int
	playing   bool
	since     time.Time // when the first waiting packet came
	ranDry    time.Time
	concealed int
	pcm       []int16 // decoded but not played
}

func newPlayer() *player {
	return &player{dec: newDecoder(), waiting: map[uint16]*rtp.Packet{}, depth: minDepth}
}

func newDecoder() opus.Decoder {
	d, err := opus.NewDecoderWithOutput(sampleRate, 1)
	if err != nil {
		panic(err) // the options are constant
	}
	return d
}

func (p *player) push(k *rtp.Packet, now time.Time) {
	seq := k.SequenceNumber
	ahead := int16(seq - p.seq) //nolint:gosec // sequence numbers wrap around
	switch {
	case len(p.waiting) == 0 && !p.playing:
		if ahead < 0 && ahead > -50 && !k.Marker {
			return // it comes after its place was passed
		}
		if !k.Marker && now.Sub(p.ranDry) < time.Second {
			// It ran dry in the middle of a call, so wait longer from now on.
			p.depth = min(p.depth+2, maxDepth)
		} else if k.Marker && p.depth > minDepth {
			p.depth--
		}
		p.seq, p.since = seq, now
	case ahead < 0 && !p.playing && ahead > -maxDepth:
		p.seq = seq // the first packets came in the wrong order
	case ahead < 0:
		return
	}
	p.waiting[seq] = k
}

// next returns 20 ms of audio, or nil if there is nothing to play now.
func (p *player) next(now time.Time) []int16 {
	for len(p.pcm) < frameSamples {
		if !p.advance(now) {
			return nil
		}
	}
	frame := p.pcm[:frameSamples]
	p.pcm = p.pcm[frameSamples:]
	return frame
}

func (p *player) advance(now time.Time) bool {
	if !p.playing {
		// A very short call may never fill the buffer, so time counts too.
		if len(p.waiting) == 0 || len(p.waiting) < p.depth && now.Sub(p.since) < time.Duration(p.depth)*frameTime {
			return false
		}
		p.playing, p.concealed = true, 0
	}
	if len(p.waiting) > p.depth+spare {
		p.skip()
	}
	k := p.waiting[p.seq]
	switch {
	case k != nil:
		delete(p.waiting, p.seq)
		p.seq++
		p.concealed = 0
		if k.Marker {
			p.dec = newDecoder() // a new talker
		}
		out := make([]int16, maxPacketSamples)
		n, err := p.dec.DecodeToInt16(k.Payload, out)
		if err != nil || n == 0 {
			n = frameSamples // silence instead of a damaged packet
			clear(out)
		}
		p.pcm = append(p.pcm, out[:n]...)
	case len(p.waiting) > 0:
		// A packet is missing, but later ones are here.
		if p.concealed++; p.concealed > maxConceal {
			p.skip()
			return true
		}
		p.seq++
		out := make([]int16, frameSamples)
		var err error
		if following := p.waiting[p.seq]; following != nil && !following.Marker {
			err = p.dec.DecodeFEC(following.Payload, out)
		} else {
			err = p.dec.DecodePLC(out)
		}
		if err != nil {
			clear(out)
		}
		p.pcm = append(p.pcm, out...)
	default:
		// Either the call has ended or the network is late.
		if p.concealed++; p.concealed > maxConceal {
			p.playing, p.ranDry = false, now
			return false
		}
		out := make([]int16, frameSamples)
		if err := p.dec.DecodePLC(out); err != nil {
			clear(out)
		}
		p.pcm = append(p.pcm, out...)
	}
	return true
}

// skip moves on to the first packet that is here, and drops packets until no
// more than the wanted depth is waiting.
func (p *player) skip() {
	for len(p.waiting) > 0 && (p.waiting[p.seq] == nil || len(p.waiting) > p.depth) {
		k := p.waiting[p.seq]
		delete(p.waiting, p.seq)
		p.seq++
		if k != nil && k.Marker {
			p.dec = newDecoder()
		}
	}
	p.concealed = 0
}
