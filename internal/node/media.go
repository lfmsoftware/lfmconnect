// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/opus"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

const (
	// keyedInterval is the time between ticks over UDP while transmitting, so
	// that several can be lost before PTT is released.
	keyedInterval = 100 * time.Millisecond
	// probeInterval is the same while nothing comes back over UDP.
	probeInterval = 500 * time.Millisecond
	// newSocketAfter is the silence after which the node tries from another
	// port. A router may have a stale entry for the old one, or the node may
	// have a new address.
	newSocketAfter = 10 * time.Second
	sortCheck      = 5 * time.Millisecond
)

// speech is 20 ms of a call that the radio receives.
type speech struct {
	call uint64
	opus []byte
}

// media carries one connection's speech and heartbeats over UDP. It only ever
// sends first, so nothing needs to be opened on the node's side.
type media struct {
	a      *Agent
	path   *link.Path
	remote netip.AddrPort
	log    *slog.Logger

	speech chan speech
	in     chan link.Packet

	mu     sync.Mutex
	socket *net.UDPConn
}

func newMedia(a *Agent, m *link.Media, host netip.Addr) (*media, error) {
	if m.Port < 1 || m.Port > 65535 || !host.IsValid() {
		return nil, errors.New("no usable address for UDP")
	}
	path, err := link.NewPath(m, false)
	if err != nil {
		return nil, err
	}
	return &media{
		a: a, path: path, log: a.log,
		remote: netip.AddrPortFrom(host, uint16(m.Port)), //nolint:gosec // checked above
		speech: make(chan speech, 50), in: make(chan link.Packet, 64),
	}, nil
}

// run works until ctx ends.
func (m *media) run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() { m.play(ctx) })
	defer m.close()

	var opened, ticked time.Time
	up := false
	var framer link.Framer
	check := time.NewTicker(keyedInterval)
	defer check.Stop()
	for {
		if now := time.Now(); now.Sub(opened) > newSocketAfter && now.Sub(m.path.Heard()) > newSocketAfter {
			opened = now
			m.open(ctx, &wg)
		}
		interval := probeInterval
		switch {
		case m.a.keyer.current() != 0:
			interval = keyedInterval
		case time.Since(m.path.Heard()) < link.PathTimeout:
			interval = link.BeatInterval
		}
		// The ticker is not exact, so half a step early is on time.
		if time.Since(ticked) > interval-keyedInterval/2 {
			ticked = time.Now()
			m.send(link.Packet{Tick: m.a.keyer.nextTick()})
		}
		if now := m.path.Up(); now != up {
			up = now
			m.log.Info("speech and heartbeats over UDP", "working", up)
			m.a.note("UDP works", up)
		}
		select {
		case <-ctx.Done():
			return
		case <-check.C:
		case s := <-m.speech:
			p := link.Packet{Spurt: s.call, Audio: framer.Next(s.call, s.opus)}
			if p.Audio != nil && (!m.path.Up() || !m.send(p)) {
				m.a.queue(outMessage{websocket.MessageBinary, p.Encode()})
			}
		}
	}
}

// send returns false if the packet cannot go over UDP.
func (m *media) send(p link.Packet) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.socket == nil {
		return false
	}
	b := m.path.Seal(p)
	if b == nil {
		return false
	}
	_, err := m.socket.Write(b)
	return err == nil
}

func (m *media) close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.socket != nil {
		_ = m.socket.Close()
		m.socket = nil
	}
}

func (m *media) open(ctx context.Context, wg *sync.WaitGroup) {
	m.close()
	conn, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(m.remote))
	if err != nil {
		m.log.Debug("cannot use UDP", "error", err)
		return
	}
	m.mu.Lock()
	m.socket = conn
	m.mu.Unlock()
	wg.Go(func() {
		buf := make([]byte, 2048)
		for {
			n, err := conn.Read(buf)
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil {
				// For example, the control node is restarting.
				select {
				case <-ctx.Done():
				case <-time.After(keyedInterval):
				}
				continue
			}
			p, _, err := m.path.Open(buf[:n])
			if err != nil {
				continue
			}
			m.receive(p)
		}
	})
}

// receive takes a packet that came over UDP or the WebSocket.
func (m *media) receive(p link.Packet) {
	if p.Beat != 0 {
		m.a.keyer.beat(link.Beat{Tick: p.Tick, Spurt: p.Spurt, N: p.Beat})
	}
	if p.Audio != nil {
		select {
		case m.in <- p:
		default: // late audio would be useless
		}
	}
}

// play puts the speech for the radio in order and decodes it.
func (m *media) play(ctx context.Context) {
	var (
		sorter link.Sorter
		dec    opus.Decoder
		spurt  uint64
		pcm    = make([]int16, maxPacketSamples)
	)
	for {
		var again <-chan time.Time
		if sorter.Waiting() {
			again = time.After(sortCheck)
		}
		select {
		case <-ctx.Done():
			return
		case <-again:
		case p := <-m.in:
			if p.Spurt != m.a.keyer.current() {
				continue
			}
			if p.Spurt != spurt {
				var err error
				if dec, err = opus.NewDecoderWithOutput(radio.SampleRate, 1); err != nil {
					m.log.Error("could not decode audio", "error", err)
					continue
				}
				spurt = p.Spurt
			}
			sorter.Push(p.Spurt, p.Audio)
		}
		for {
			packet, ok := sorter.Pop(time.Now())
			if !ok {
				break
			}
			if spurt != m.a.keyer.current() {
				continue // the turn has ended
			}
			m.a.transmit(&dec, packet, pcm)
		}
	}
}
