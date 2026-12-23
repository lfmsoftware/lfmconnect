// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"
)

const (
	// maxSignInName is how much of a typed name is kept, in characters. An
	// email address cannot be longer.
	maxSignInName = 254
	// maxSignIns is how many sign-ins are checked or wait at once.
	maxSignIns = 8
	// bodyTime is how long the body of a request may take to arrive.
	bodyTime = 10 * time.Second
	// maxNetworkConns is how many connections one network may have on a port.
	maxNetworkConns = 200
	// maxConns is how many a port has in all. Known networks may exceed it.
	maxConns = 2000
)

// networkOf returns what counts as one client. An IPv6 customer normally has at
// least 2^64 addresses, so all of those count together.
func networkOf(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	p, err := a.Prefix(64)
	if err != nil {
		return ip
	}
	return p.String()
}

func (s *Server) knownUser(network string) bool { return s.sessions.Known(network, "") }

func (s *Server) knownNode(network string) bool {
	_, ok := s.nodeNetworks.Load(network)
	return ok
}

// limitTime closes a connection whose request body does not arrive in time.
// Requests without a body, such as downloads and WebSockets, are not affected.
func limitTime(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 {
			_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(bodyTime)) // works on every real connection
		}
		next.ServeHTTP(w, r)
	})
}

// connLimiter is a listener that closes connections over the limits at once.
type connLimiter struct {
	net.Listener
	trusted []netip.Prefix // reverse proxies, which carry many clients
	known   func(network string) bool

	mu    sync.Mutex
	open  map[string]int // by network
	total int
}

func (s *Server) limitConns(l net.Listener, known func(string) bool) net.Listener {
	return &connLimiter{Listener: l, trusted: s.cfg.TrustedProxies, known: known, open: map[string]int{}}
}

// Accept implements net.Listener.
func (l *connLimiter) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		ap, err := netip.ParseAddrPort(c.RemoteAddr().String())
		if err != nil {
			_ = c.Close()
			continue
		}
		ip := ap.Addr().Unmap()
		if slices.ContainsFunc(l.trusted, func(p netip.Prefix) bool { return p.Contains(ip) }) {
			return c, nil
		}
		network := networkOf(ip.String())
		if !l.take(network) {
			_ = c.Close()
			continue
		}
		return &limitedConn{Conn: c, release: sync.OnceFunc(func() { l.give(network) })}, nil
	}
}

func (l *connLimiter) take(network string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.open[network] >= maxNetworkConns || l.total >= maxConns && !l.known(network) {
		return false
	}
	l.open[network]++
	l.total++
	return true
}

func (l *connLimiter) give(network string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.total--
	if l.open[network]--; l.open[network] == 0 {
		delete(l.open, network)
	}
}

type limitedConn struct {
	net.Conn
	release func()
}

func (c *limitedConn) Close() error {
	c.release()
	return c.Conn.Close()
}
