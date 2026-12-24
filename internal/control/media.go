// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/pion/transport/v5"
	"github.com/pion/transport/v5/stdnet"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

// Radio nodes share the UDP port of the browsers' audio, so that they need no
// opening of their own in a firewall. The first byte tells the two apart.

// sharedNet opens UDP sockets that keep the radio nodes' packets from WebRTC.
type sharedNet struct {
	*stdnet.Net
	onPacket func(*net.UDPConn, netip.AddrPort, []byte)
}

// ListenUDP implements transport.Net.
func (n sharedNet) ListenUDP(network string, addr *net.UDPAddr) (transport.UDPConn, error) {
	conn, err := net.ListenUDP(network, addr)
	if err != nil {
		return nil, err
	}
	return &sharedConn{conn, n.onPacket}, nil
}

type sharedConn struct {
	*net.UDPConn
	onPacket func(*net.UDPConn, netip.AddrPort, []byte)
}

// ReadFromAddrPort implements ice.AddrPortReaderWriter.
func (c *sharedConn) ReadFromAddrPort(b []byte) (int, netip.AddrPort, error) {
	for {
		n, from, err := c.ReadFromUDPAddrPort(b)
		if err != nil || n == 0 || b[0] != link.PacketMark {
			return n, from, err
		}
		c.onPacket(c.UDPConn, from, b[:n])
	}
}

// WriteToAddrPort implements ice.AddrPortReaderWriter.
func (c *sharedConn) WriteToAddrPort(b []byte, to netip.AddrPort) (int, error) {
	return c.WriteToUDPAddrPort(b, to)
}

// ReadFrom implements net.PacketConn.
func (c *sharedConn) ReadFrom(b []byte) (int, net.Addr, error) {
	n, from, err := c.ReadFromAddrPort(b)
	if err != nil {
		return n, nil, err
	}
	return n, net.UDPAddrFromAddrPort(from), nil
}

// speech is 20 ms of a talk spurt. opus is empty if it was lost on the way here.
type speech struct {
	spurt uint64
	opus  []byte
}

// nodeMedia carries one radio's speech and heartbeats over UDP.
type nodeMedia struct {
	l    *radioLink
	id   [8]byte
	path *link.Path

	speech chan speech
	in     chan link.Packet
	beat   chan struct{}

	// Where the newest packet came from. Address translation can change it.
	mu   sync.Mutex
	conn *net.UDPConn
	from netip.AddrPort
}

// offerMedia prepares UDP for a radio and returns what its node must know.
func (s *Server) offerMedia(l *radioLink) (*nodeMedia, *link.Media, error) {
	offer := link.NewMedia(s.cfg.MediaPort)
	path, err := link.NewPath(offer, true)
	if err != nil {
		return nil, nil, err
	}
	m := &nodeMedia{
		l: l, id: [8]byte(offer.ID), path: path,
		speech: make(chan speech, 50), in: make(chan link.Packet, 64), beat: make(chan struct{}, 1),
	}
	return m, offer, nil
}

// nodePacket takes a packet from a UDP port. It must return at once, because
// the browsers' audio waits meanwhile.
func (s *Server) nodePacket(conn *net.UDPConn, from netip.AddrPort, b []byte) {
	id, ok := link.PathID(b)
	if !ok {
		return
	}
	v, ok := s.paths.Load(id)
	if !ok {
		return
	}
	m := v.(*nodeMedia) //nolint:errcheck,forcetypeassert // paths holds nothing else
	p, newest, err := m.path.Open(b)
	if err != nil {
		return
	}
	if newest {
		m.mu.Lock()
		moved := m.from.IsValid() && m.from != from
		m.conn, m.from = conn, from
		m.mu.Unlock()
		if moved {
			m.l.s.log.Info("a radio node's UDP address changed", "radio", m.l.radio.Name, "from", from)
		}
	}
	m.receive(p)
}

// receive takes a packet that came over UDP or the WebSocket.
func (m *nodeMedia) receive(p link.Packet) {
	m.l.ticked(p.Tick)
	if p.Audio != nil {
		select {
		case m.in <- p:
		default: // late audio would be useless
		}
	}
}

// send returns false if the packet cannot go over UDP.
func (m *nodeMedia) send(p link.Packet) bool {
	m.mu.Lock()
	conn, to := m.conn, m.from
	m.mu.Unlock()
	if conn == nil {
		return false
	}
	b := m.path.Seal(p)
	if b == nil {
		return false
	}
	_, err := conn.WriteToUDPAddrPort(b, to)
	return err == nil
}

func (m *nodeMedia) run(ctx context.Context) {
	m.l.s.paths.Store(m.id, m)
	defer m.l.s.paths.Delete(m.id)
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() { m.hear(ctx) })

	packet := func() link.Packet {
		b := m.l.nextBeat()
		return link.Packet{Tick: b.Tick, Beat: b.N, Spurt: b.Spurt}
	}
	up := false
	var framer link.Framer
	ticker := time.NewTicker(link.BeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.beat:
			m.send(packet())
		case <-ticker.C:
			m.send(packet())
			if now := m.path.Up(); now != up {
				up = now
				m.l.s.log.Info("radio's speech and heartbeats over UDP", "radio", m.l.radio.Name, "working", up)
				m.l.s.nudgeBrowsers()
			}
		case s := <-m.speech:
			a := framer.Next(s.spurt, s.opus)
			// Every packet of speech is also a beat, so the radio keeps
			// transmitting as long as any of them arrive.
			p := packet()
			if a == nil || p.Spurt != s.spurt {
				continue // lost before it came here, or the turn is over
			}
			p.Audio = a
			if m.path.Up() && m.send(p) {
				continue
			}
			select {
			case m.l.audio <- p.Encode():
			default: // the link is stuck; late audio would be useless
			}
		}
	}
}

// hear puts the radio's received speech in order and gives it to the talkgroup.
func (m *nodeMedia) hear(ctx context.Context) {
	var (
		sorter link.Sorter
		call   uint64
	)
	for {
		var again <-chan time.Time
		if sorter.Waiting() {
			again = time.After(5 * time.Millisecond)
		}
		select {
		case <-ctx.Done():
			return
		case <-again:
		case p := <-m.in:
			if p.Spurt < call {
				continue // the end of an earlier call, overtaken by this one
			}
			call = p.Spurt
			sorter.Push(call, p.Audio)
		}
		for {
			opus, ok := sorter.Pop(time.Now())
			if !ok {
				break
			}
			m.l.s.hub.Audio(m.l.radio.Talkgroup, m.l.member(), opus)
		}
	}
}
