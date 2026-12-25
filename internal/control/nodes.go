// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

func (s *Server) nodeTLS() *tls.Config {
	base := &tls.Config{
		MinVersion:     tls.VersionTLS13,
		GetCertificate: newServerCerts(s.id, link.ServerName).get,
		// A node that is enrolling has no certificate yet. The links
		// themselves require one.
		ClientAuth: tls.VerifyClientCertIfGiven,
	}
	config := base.Clone()
	config.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) {
		c := base.Clone()
		c.ClientCAs = s.nodeClients()
		return c, nil
	}
	return config
}

func (s *Server) nodeHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+link.EnrolPath, s.enrolNode)
	mux.HandleFunc("GET "+link.NodePath, s.serveRadio)
	mux.HandleFunc("GET "+link.SetupPath, s.serveNodeSetup)
	mux.HandleFunc("GET "+link.UpdatePath, s.serveUpdate)
	mux.HandleFunc("POST "+link.JoinPath, s.joinCluster)
	mux.HandleFunc("GET "+link.ClusterPath, s.serveControl)
	mux.HandleFunc("POST "+link.TakeoverPath, s.heardTakeover)
	return mux
}

func (s *Server) enrolNode(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	try := "enrol|" + networkOf(ip)
	if !s.limiter.Try(time.Now(), try) {
		http.Error(w, "too many tries, wait a while", http.StatusTooManyRequests)
		return
	}
	var req link.EnrolRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	cert, err := s.id.nodeCert(req.NodeID, req.CSR)
	if err != nil {
		http.Error(w, "unusable certificate request", http.StatusBadRequest)
		return
	}
	err = s.store.Commit("node:"+req.NodeID,
		store.Change{EnrolRadio: &store.Enrol{Node: req.NodeID, KeyHash: link.KeyHash(cert)}},
		func(st *store.State) error {
			n := st.Nodes[req.NodeID]
			valid := len(n.EnrolHash) > 0 && time.Now().Before(n.EnrolExpires) &&
				subtle.ConstantTimeCompare(auth.Hash(req.Token), n.EnrolHash) == 1
			if !valid {
				return errBadEnrolment
			}
			return nil
		})
	if errors.Is(err, errBadEnrolment) {
		s.log.Warn("refused an enrolment", "node", req.NodeID, "from", ip)
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		s.log.Error("could not enrol a radio node", "error", err)
		http.Error(w, "the control node could not save the enrolment", http.StatusInternalServerError)
		return
	}
	s.limiter.Succeeded(try)
	s.log.Info("radio node enrolled", "node", req.NodeID, "from", ip)
	writeJSON(w, link.EnrolResponse{Certificate: cert.Raw})
}

var errBadEnrolment = errors.New("the enrolment code has been used, replaced or has expired")

// acceptsKey reports whether the key belongs to the node's current computer.
func acceptsKey(st *store.State, nodeID string, keyHash []byte) bool {
	n, ok := st.Nodes[nodeID]
	return ok && len(n.KeyHash) > 0 && subtle.ConstantTimeCompare(n.KeyHash, keyHash) == 1
}

// nodeCert returns the node that a request comes from, or refuses it.
func (s *Server) nodeCert(w http.ResponseWriter, r *http.Request) (nodeID string, keyHash []byte, ok bool) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		http.Error(w, "a radio node certificate is required", http.StatusForbidden)
		return "", nil, false
	}
	cert := r.TLS.PeerCertificates[0]
	nodeID, keyHash = cert.Subject.CommonName, link.KeyHash(cert)
	if st := s.store.State(); !acceptsKey(st, nodeID, keyHash) || s.removed(st) {
		http.Error(w, "this radio node is not accepted", http.StatusForbidden)
		return "", nil, false
	}
	s.nodeNetworks.Store(networkOf(s.clientIP(r)), true)
	return nodeID, keyHash, true
}

// radioLink is the connection to one radio on its node. It is the radio's
// member in its talkgroup.
type radioLink struct {
	s       *Server
	radio   store.Radio
	keyHash []byte
	conn    *websocket.Conn
	cancel  context.CancelCauseFunc
	muted   atomic.Bool // received for too long

	audio chan []byte // messages for the WebSocket
	beat  chan struct{}

	mu     sync.Mutex
	media  *nodeMedia // nil without UDP
	beats  uint64
	tick   uint64
	spurt  uint64
	hello  link.Hello
	status link.Status
	// floor is what the talkgroup wants the radio to transmit. While test is
	// not zero, the radio transmits a test tone instead.
	floor uint64
	test  uint64
}

func (l *radioLink) member() string { return radioMember(l.radio.ID) }

// radioMember is the name of a radio in the hub.
func radioMember(radioID string) string { return "radio:" + radioID }

func (l *radioLink) close(why string) { l.cancel(errors.New(why)) }

// FloorChanged implements core.Sink. The radio transmits when anyone else has
// the floor.
func (l *radioLink) FloorChanged(_ string, f core.Floor) {
	spurt := f.Spurt
	if f.Member == l.member() {
		spurt = 0
	}
	l.mu.Lock()
	l.floor = spurt
	if spurt != 0 {
		l.test = 0 // people come before tests
	}
	if l.test == 0 {
		l.spurt = spurt
	}
	l.mu.Unlock()
	l.beatNow()
}

// RadioMuted implements core.Sink.
func (l *radioLink) RadioMuted(_, member string, muted bool) {
	if member != l.member() {
		return
	}
	l.muted.Store(muted)
	if muted {
		l.s.audit(member, "receive time-out", l.radio.Name)
	}
}

func (l *radioLink) beatNow() {
	select {
	case l.beat <- struct{}{}:
	default:
	}
	if m := l.udp(); m != nil {
		select {
		case m.beat <- struct{}{}:
		default:
		}
	}
}

// udp returns the radio's UDP side, or nil without one.
func (l *radioLink) udp() *nodeMedia {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.media
}

// ticked notes a tick from the node. Ticks can overtake each other.
func (l *radioLink) ticked(tick uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tick = max(l.tick, tick)
}

// nextBeat tells the node what to transmit now.
func (l *radioLink) nextBeat() link.Beat {
	listenOnly := l.listenOnly()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beats++
	b := link.Beat{Tick: l.tick, Spurt: l.spurt, N: l.beats}
	if listenOnly {
		b.Spurt = 0
	}
	return b
}

// Audio implements core.Sink.
func (l *radioLink) Audio(_ string, spurt uint64, opus []byte) {
	if m := l.udp(); m != nil {
		select {
		case m.speech <- speech{spurt, bytes.Clone(opus)}:
		default:
		}
		return
	}
	if len(opus) == 0 {
		return
	}
	select {
	case l.audio <- link.EncodeAudio(spurt, opus):
	default: // the link is stuck; late audio would be useless
	}
}

func (l *radioLink) snapshot() (link.Hello, link.Status) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.hello, l.status
}

// channelInUse returns the number of the channel that a radio is on, or 0 if
// nobody knows. A card that cannot change channel does not know it either, so
// then it is the one that was written down.
func channelInUse(d radio.Details, h link.Hello, st link.Status) int {
	if h.Capabilities.Channels > 1 {
		return st.Channel
	}
	return d.Current
}

// listenOnly reports whether the radio is on a channel without a transmit
// frequency.
func (l *radioLink) listenOnly() bool {
	d := l.s.store.State().Radios[l.radio.ID].Details
	hello, status := l.snapshot()
	if hello.Capabilities.Channels > 1 && status.Channel == 0 {
		return true // the radio has not told its channel yet
	}
	c, ok := d.Channel(channelInUse(d, hello, status))
	return ok && c.TX == 0
}

// accepts reports whether the link may stay open under the configuration st.
// A changed card or setting ends it, and the node then connects again.
func (l *radioLink) accepts(st *store.State) error {
	rd, ok := st.Radios[l.radio.ID]
	switch {
	case !ok:
		return errors.New("this radio has been removed")
	case rd.Node != l.radio.Node || !acceptsKey(st, rd.Node, l.keyHash):
		return errors.New("this radio node has been replaced")
	case (rd.Interface == nil) != (l.radio.Interface == nil) || rd.Interface != nil && *rd.Interface != *l.radio.Interface:
		return errors.New("the radio's interface has been changed")
	}
	return nil
}

func (s *Server) serveRadio(w http.ResponseWriter, r *http.Request) {
	nodeID, keyHash, ok := s.nodeCert(w, r)
	if !ok {
		return
	}
	radioID := r.URL.Query().Get(link.RadioParam)
	needsInterface := radioID != ""
	if !needsInterface {
		radioID = nodeID // a node from before v0.3
	}
	rd, ok := s.store.State().Radios[radioID]
	if !ok || rd.Node != nodeID || needsInterface && rd.Interface == nil {
		http.Error(w, "this node does not run that radio", http.StatusForbidden)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxMessage)

	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	l := &radioLink{
		s: s, radio: rd, keyHash: keyHash, conn: conn, cancel: cancel,
		audio: make(chan []byte, 50), beat: make(chan struct{}, 1),
	}
	s.mu.Lock()
	if old := s.radios[radioID]; old != nil {
		old.close("the radio node connected again")
	}
	s.radios[radioID] = l
	s.mu.Unlock()
	// The configuration may have changed since the check above.
	if err := l.accepts(s.store.State()); err != nil {
		l.cancel(err)
	}

	log := s.log.With("radio", l.radio.Name)
	log.Info("radio connected", "from", s.clientIP(r))
	go func() { cancel(l.write(ctx)) }()
	var dog link.Watchdog
	go func() { cancel(dog.Run(ctx, func() bool { m := l.udp(); return m != nil && m.path.Up() })) }()
	err = s.readRadio(ctx, l, &dog)
	if cause := context.Cause(ctx); cause != nil {
		err = cause
	}

	s.mu.Lock()
	current := s.radios[radioID] == l
	if current {
		delete(s.radios, radioID)
	}
	s.mu.Unlock()
	if current {
		s.hub.Leave(l.radio.Talkgroup, l.member())
	}
	log.Warn("radio disconnected", "why", err)
	s.nudgeBrowsers()
}

func (l *radioLink) write(ctx context.Context) error {
	write := func(kind websocket.MessageType, b []byte) error {
		wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		defer cancel()
		return l.conn.Write(wctx, kind, b)
	}
	var sent time.Time
	beat := func() error {
		sent = time.Now()
		next := l.nextBeat()
		b, err := json.Marshal(link.ToNode{Beat: &next})
		if err != nil {
			return err
		}
		return write(websocket.MessageText, b)
	}
	ticker := time.NewTicker(link.BeatInterval)
	defer ticker.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.beat:
			err = beat()
		case <-ticker.C:
			if l.relaxed() && time.Since(sent) < link.RelaxedInterval {
				continue
			}
			err = beat()
		case b := <-l.audio:
			// Send a waiting beat first, so that the first syllable is not
			// dropped by a node that is not transmitting yet.
			select {
			case <-l.beat:
				err = beat()
			default:
			}
			if err == nil {
				err = write(websocket.MessageBinary, b)
			}
		}
		if err != nil {
			return err
		}
	}
}

// relaxed reports whether UDP carries the heartbeats and nothing is transmitted.
func (l *radioLink) relaxed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.media != nil && l.spurt == 0 && l.media.path.Up()
}

// startMedia offers UDP to the node. It must run before anything is sent in
// the format that goes with it.
func (l *radioLink) startMedia(ctx context.Context) error {
	m, offer, err := l.s.offerMedia(l)
	if err != nil {
		return err
	}
	b, err := json.Marshal(link.ToNode{Media: offer})
	if err != nil {
		return err
	}
	wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	if err := l.conn.Write(wctx, websocket.MessageText, b); err != nil {
		return err
	}
	l.mu.Lock()
	l.media = m
	l.mu.Unlock()
	go m.run(ctx)
	return nil
}

func (s *Server) readRadio(ctx context.Context, l *radioLink, dog *link.Watchdog) error {
	joined := false
	for {
		kind, b, err := l.conn.Read(ctx)
		if err != nil {
			return err
		}
		dog.Heard()
		if kind == websocket.MessageBinary {
			if m := l.udp(); m != nil && len(b) > 0 && b[0] == link.PacketMark {
				if p, err := link.DecodePacket(b); err == nil {
					m.receive(p)
				}
			} else if _, packet, err := link.DecodeAudio(b); err == nil && joined {
				s.hub.Audio(l.radio.Talkgroup, l.member(), packet)
			}
			continue
		}
		var m link.FromNode
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("unreadable message: %w", err)
		}
		switch {
		case m.Hello != nil && !joined:
			l.mu.Lock()
			l.hello = *m.Hello
			l.mu.Unlock()
			if m.Hello.UDP {
				if err := l.startMedia(ctx); err != nil {
					return err
				}
			}
			err := s.hub.Join(l.radio.Talkgroup, core.Member{
				ID: l.member(), Name: l.radio.Name, Kind: core.KindRadio,
				Networks: []string{l.radio.Network}, CanTalk: true, Sink: l,
			})
			if err != nil {
				return err
			}
			joined = true
		case m.Tick != 0:
			l.ticked(m.Tick)
		case m.Status != nil:
			l.mu.Lock()
			changed := l.status != *m.Status
			l.status = *m.Status
			l.mu.Unlock()
			if changed {
				s.nudgeBrowsers()
			}
		case m.Timeout != 0:
			s.log.Warn("the time-out timer cut a transmission", "radio", l.radio.Name)
			s.audit(l.member(), "transmit time-out", l.radio.Name)
			s.hub.Cancel(l.radio.Talkgroup, m.Timeout)
		}
	}
}

// radioNow is what is known about a radio that is connected to some control node.
type radioNow struct {
	link.RadioPresence
	local  *radioLink   // nil if it is connected to another control node
	remote *controlLink // leads to that control node
}

func (r radioNow) hello() link.Hello {
	return link.Hello{Capabilities: radio.Capabilities{Channels: r.Channels}, MaxTX: r.MaxTX}
}

// findRadio finds a connected radio, wherever it is.
func (s *Server) findRadio(id string) (radioNow, bool) {
	s.mu.Lock()
	l := s.radios[id]
	s.mu.Unlock()
	if l == nil {
		p, via, ok := s.remoteRadio(id)
		return radioNow{p, nil, via}, ok
	}
	hello, status := l.snapshot()
	m := l.udp()
	return radioNow{link.RadioPresence{
		ID: id, Control: s.cfg.Name, Status: status, Channels: hello.Capabilities.Channels, MaxTX: hello.MaxTX,
		Muted: l.muted.Load(), UDP: m != nil && m.path.Up(),
	}, l, nil}, true
}

// setChannel asks a radio node to change channel, for a user who may do it.
func (s *Server) setChannel(ctx context.Context, user, radioID string, channel int) error {
	r, ok := s.findRadio(radioID)
	if !ok {
		return errors.New("the radio is offline")
	}
	if channel < 1 || channel > r.Channels {
		return errors.New("the radio does not have that channel")
	}
	// The other channels may be empty or meant for something else.
	if d := s.store.State().Radios[radioID].Details; len(d.Channels) > 0 {
		if _, ok := d.Channel(channel); !ok {
			return errors.New("that channel is not in the radio's channel list")
		}
	}
	if r.Status.Transmitting {
		return errors.New("the radio is transmitting")
	}
	if r.local == nil {
		r.remote.tell(link.ClusterMessage{Channel: &link.ChannelRequest{Radio: radioID, Channel: channel, User: user}})
		return nil
	}
	b, err := json.Marshal(link.ToNode{SetChannel: channel})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	return r.local.conn.Write(ctx, websocket.MessageText, b)
}
