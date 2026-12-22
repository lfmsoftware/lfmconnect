// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/khuopio/lfmconnect/internal/auth"
	"github.com/khuopio/lfmconnect/internal/core"
	"github.com/khuopio/lfmconnect/internal/link"
	"github.com/khuopio/lfmconnect/internal/store"
)

func (s *Server) nodeTLS() *tls.Config {
	pool := x509.NewCertPool()
	pool.AddCert(s.id.ca)
	return &tls.Config{
		MinVersion:     tls.VersionTLS13,
		GetCertificate: newServerCerts(s.id, link.ServerName).get,
		ClientCAs:      pool,
		// A node that is enrolling has no certificate yet. The node link
		// itself requires one.
		ClientAuth: tls.VerifyClientCertIfGiven,
	}
}

func (s *Server) nodeHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+link.EnrolPath, s.enrolNode)
	mux.HandleFunc("GET "+link.NodePath, s.serveNode)
	mux.HandleFunc("GET "+link.UpdatePath, s.serveUpdate)
	return mux
}

func (s *Server) enrolNode(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if !s.limiter.Allow("enrol|"+ip, time.Now()) {
		http.Error(w, "too many tries, wait a while", http.StatusTooManyRequests)
		return
	}
	var req link.EnrolRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	cert, err := s.id.nodeCert(req.RadioID, req.CSR)
	if err != nil {
		http.Error(w, "unusable certificate request", http.StatusBadRequest)
		return
	}
	err = s.store.Commit("radio:"+req.RadioID,
		store.Change{EnrolRadio: &store.Enrol{Radio: req.RadioID, KeyHash: link.KeyHash(cert)}},
		func(st *store.State) error {
			rd := st.Radios[req.RadioID]
			valid := len(rd.EnrolHash) > 0 && time.Now().Before(rd.EnrolExpires) &&
				subtle.ConstantTimeCompare(auth.Hash(req.Token), rd.EnrolHash) == 1
			if !valid {
				return errBadEnrolment
			}
			return nil
		})
	if errors.Is(err, errBadEnrolment) {
		s.limiter.Failed("enrol|"+ip, time.Now())
		s.log.Warn("refused an enrolment", "radio", req.RadioID, "from", ip)
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		s.log.Error("could not enrol a radio node", "error", err)
		http.Error(w, "the control node could not save the enrolment", http.StatusInternalServerError)
		return
	}
	s.log.Info("radio node enrolled", "radio", req.RadioID, "from", ip)
	writeJSON(w, link.EnrolResponse{Certificate: cert.Raw})
}

var errBadEnrolment = errors.New("the enrolment code has been used, replaced or has expired")

func acceptsKey(st *store.State, radioID string, keyHash []byte) bool {
	rd, ok := st.Radios[radioID]
	return ok && len(rd.KeyHash) > 0 && subtle.ConstantTimeCompare(rd.KeyHash, keyHash) == 1
}

// radioLink is the connection to one radio node. It is the radio's member in
// its talkgroup.
type radioLink struct {
	radio   store.Radio
	keyHash []byte
	conn    *websocket.Conn
	cancel  context.CancelCauseFunc

	audio chan []byte
	beat  chan struct{}

	mu     sync.Mutex
	tick   uint64
	spurt  uint64
	hello  link.Hello
	status link.Status
	update link.UpdateStatus
}

func (l *radioLink) member() string { return "radio:" + l.radio.ID }

func (l *radioLink) close(why string) { l.cancel(errors.New(why)) }

// FloorChanged implements core.Sink. The radio transmits when anyone else has
// the floor.
func (l *radioLink) FloorChanged(_ string, f core.Floor) {
	spurt := f.Spurt
	if f.Member == l.member() {
		spurt = 0
	}
	l.mu.Lock()
	l.spurt = spurt
	l.mu.Unlock()
	select {
	case l.beat <- struct{}{}:
	default:
	}
}

// Audio implements core.Sink.
func (l *radioLink) Audio(_ string, spurt uint64, opus []byte) {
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

// acceptedNode checks the certificate of a radio node.
func (s *Server) acceptedNode(r *http.Request) (radioID string, keyHash []byte, ok bool) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		return "", nil, false
	}
	cert := r.TLS.PeerCertificates[0]
	radioID, keyHash = cert.Subject.CommonName, link.KeyHash(cert)
	return radioID, keyHash, acceptsKey(s.store.State(), radioID, keyHash)
}

func (s *Server) serveNode(w http.ResponseWriter, r *http.Request) {
	radioID, keyHash, ok := s.acceptedNode(r)
	if !ok {
		http.Error(w, "this radio node is not accepted", http.StatusForbidden)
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
		radio: s.store.State().Radios[radioID], keyHash: keyHash, conn: conn, cancel: cancel,
		audio: make(chan []byte, 50), beat: make(chan struct{}, 1),
	}
	s.mu.Lock()
	if old := s.radios[radioID]; old != nil {
		old.close("the radio node connected again")
	}
	s.radios[radioID] = l
	s.mu.Unlock()
	// The configuration may have changed since the check above.
	if !acceptsKey(s.store.State(), radioID, keyHash) {
		l.close("this radio node has been replaced")
	}

	log := s.log.With("radio", l.radio.Name)
	log.Info("radio node connected", "from", s.clientIP(r))
	go func() { cancel(l.write(ctx)) }()
	err = s.readNode(ctx, l)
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
	log.Warn("radio node disconnected", "why", err)
	s.nudgeBrowsers()
}

func (l *radioLink) write(ctx context.Context) error {
	write := func(kind websocket.MessageType, b []byte) error {
		wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		defer cancel()
		return l.conn.Write(wctx, kind, b)
	}
	beat := func() error {
		l.mu.Lock()
		m := link.ToNode{Beat: &link.Beat{Tick: l.tick, Spurt: l.spurt}}
		l.mu.Unlock()
		b, err := json.Marshal(m)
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

func (s *Server) readNode(ctx context.Context, l *radioLink) error {
	joined := false
	for {
		rctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		kind, b, err := l.conn.Read(rctx)
		cancel()
		if err != nil {
			return err
		}
		if kind == websocket.MessageBinary {
			if _, packet, err := link.DecodeAudio(b); err == nil && joined {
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
			err := s.hub.Join(l.radio.Talkgroup, core.Member{
				ID: l.member(), Name: l.radio.Name, Kind: core.KindRadio,
				Networks: []string{l.radio.Network}, CanTalk: true, Sink: l,
			})
			if err != nil {
				return err
			}
			joined = true
		case m.Tick != 0:
			l.mu.Lock()
			l.tick = m.Tick
			l.mu.Unlock()
		case m.Status != nil:
			l.mu.Lock()
			changed := l.status != *m.Status
			l.status = *m.Status
			l.mu.Unlock()
			if changed {
				s.nudgeBrowsers()
			}
		case m.Update != nil:
			l.mu.Lock()
			l.update = *m.Update
			l.mu.Unlock()
			s.log.Info("update of a radio node", "radio", l.radio.Name, "state", m.Update.State, "version", m.Update.Version)
			s.nudgeBrowsers()
		case m.Timeout != 0:
			s.log.Warn("the time-out timer cut a transmission", "radio", l.radio.Name)
			s.audit(l.member(), "transmit time-out", l.radio.Name)
			s.hub.Cancel(l.radio.Talkgroup, m.Timeout)
		}
	}
}

// setChannel asks a radio node to change channel.
func (s *Server) setChannel(ctx context.Context, radioID string, channel int) error {
	s.mu.Lock()
	l := s.radios[radioID]
	s.mu.Unlock()
	if l == nil {
		return errors.New("the radio is offline")
	}
	hello, status := l.snapshot()
	if channel < 1 || channel > hello.Capabilities.Channels {
		return errors.New("the radio does not have that channel")
	}
	if status.Transmitting {
		return errors.New("the radio is transmitting")
	}
	b, err := json.Marshal(link.ToNode{SetChannel: channel})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	return l.conn.Write(ctx, websocket.MessageText, b)
}
