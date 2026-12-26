// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package control is the control node: it signs users in, connects radio nodes
// and browsers, and serves the web dispatcher.
package control

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/webrtc/v4"
	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// Config holds a control node's settings.
type Config struct {
	// Dir is where the database and keys are kept.
	Dir string
	// Name is this control node's name. It becomes part of new user IDs, so
	// it must not change.
	Name string
	// WebAddr serves the web dispatcher over HTTPS.
	WebAddr string
	// NodeAddr accepts radio nodes.
	NodeAddr string
	// SetupAddr serves the setup wizard until the cluster is founded. It uses
	// plain HTTP, so it must be a loopback address.
	SetupAddr string
	// NodeHost is the host and port that radio nodes use to reach NodeAddr.
	NodeHost string
	// MediaPort is the UDP port for the audio of browsers and radio nodes.
	MediaPort int
	// PublicIP is announced for browser audio when the computer is behind
	// address translation.
	PublicIP string
	// Domains are the web address's names. Certificates for them come from
	// Let's Encrypt. Without domains, or with TLSCert set, that is off.
	Domains []string
	// TLSCert and TLSKey are files with a certificate for the web address.
	TLSCert, TLSKey string
	// TrustedProxies are the networks of reverse proxies whose
	// X-Forwarded-For header is believed.
	TrustedProxies []netip.Prefix
	// NodeUpdates is a folder with updates for radio nodes. Empty means none.
	NodeUpdates string
}

// Server is a running control node.
type Server struct {
	cfg      Config
	log      *slog.Logger
	id       *identity
	store    *store.Store
	hub      *core.Hub
	media    *webrtc.API
	sessions *auth.Sessions
	limiter  auth.Limiter
	// signInPlaces and knownPlaces limit how many sign-ins are checked or wait for
	// it. Users who signed in from the same network before have their own
	// places, so that a flood from elsewhere cannot keep them out.
	signInPlaces, knownPlaces chan struct{}
	// nodeNetworks are where accepted radio nodes have connected from.
	nodeNetworks sync.Map
	// paths has the *nodeMedia of each connected radio that can use UDP, by
	// its path ID.
	paths      sync.Map
	totp       auth.TOTP
	challenges *auth.Challenges
	cluster    cluster
	tickets    tickets
	setups     authenticatorSetups
	audits     chan [3]string
	refresh    chan struct{}

	mu       sync.Mutex
	radios   map[string]*radioLink
	nodes    map[string]*nodeLink
	updates  map[string]nodeUpdate // by platform; never changes
	browsers map[*browser]struct{}

	token atomic.Pointer[tokenProblem] // nil means none

	// parrots is used only by syncHub, which never runs twice at once.
	parrots map[string]*parrot

	founded chan struct{}
}

// New opens the database and prepares a control node.
func New(cfg Config, log *slog.Logger) (*Server, error) {
	if cfg.Name == "" {
		return nil, errors.New("the control node needs a name")
	}
	host, _, err := net.SplitHostPort(cfg.SetupAddr)
	if err != nil {
		return nil, fmt.Errorf("setup address: %w", err)
	}
	if ip, err := netip.ParseAddr(host); err != nil || !ip.IsLoopback() {
		return nil, errors.New("the setup address must be a loopback address such as 127.0.0.1")
	}
	id, err := loadIdentity(cfg.Dir)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(cfg.Dir, cfg.Name, id.key)
	if err != nil {
		return nil, err
	}
	sessions, err := auth.NewSessions(st)
	if err != nil {
		_ = st.Close()
		return nil, err
	}
	s := &Server{
		cfg: cfg, log: log, id: id, store: st, sessions: sessions, hub: core.NewHub(log),
		audits:   make(chan [3]string, 256),
		refresh:  make(chan struct{}, 1),
		radios:   map[string]*radioLink{},
		nodes:    map[string]*nodeLink{},
		updates:  findUpdates(cfg.NodeUpdates, log),
		browsers: map[*browser]struct{}{},
		parrots:  map[string]*parrot{},
		founded:  make(chan struct{}),

		challenges: auth.NewChallenges(),
		cluster:    cluster{links: map[string]*controlLink{}, changed: make(chan struct{}, 1)},

		signInPlaces: make(chan struct{}, maxSignIns), knownPlaces: make(chan struct{}, maxSignIns),
	}
	if s.media, err = newMedia(cfg.MediaPort, cfg.PublicIP, s.nodePacket); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("opening the audio port: %w", err)
	}
	if st.State().Cluster != nil {
		close(s.founded)
	}
	st.OnChange(func(*store.State) { s.refreshNow() })
	st.OnEvent(s.copied)
	s.syncHub()
	return s, nil
}

// Run serves until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	defer func() { _ = s.store.Close() }()

	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() { s.writeAudits(ctx) })
	wg.Go(func() { s.housekeeping(ctx) })
	wg.Go(func() { s.runUpdates(ctx) })
	wg.Go(func() { s.watchToken(ctx) })
	serve := func(name string, srv *http.Server, l net.Listener) {
		srv.ReadHeaderTimeout = 10 * time.Second
		srv.IdleTimeout = 2 * time.Minute
		srv.MaxHeaderBytes = 32 << 10
		srv.ErrorLog = slog.NewLogLogger(s.log.With("server", name).Handler(), slog.LevelDebug)
		srv.BaseContext = func(net.Listener) context.Context { return ctx }
		wg.Go(func() {
			if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
				cancel(fmt.Errorf("%s: %w", name, err))
			}
		})
		context.AfterFunc(ctx, func() { _ = srv.Close() })
	}

	select {
	case <-s.founded:
	default:
		if err := s.runSetup(ctx); err != nil {
			return err
		}
	}
	if ctx.Err() != nil {
		return nil //nolint:nilerr // stopping on request is not a failure
	}

	webTLS, err := s.webTLS()
	if err != nil {
		return err
	}
	lc := net.ListenConfig{}
	web, err := lc.Listen(ctx, "tcp", s.cfg.WebAddr)
	if err != nil {
		return err
	}
	nodes, err := lc.Listen(ctx, "tcp", s.cfg.NodeAddr)
	if err != nil {
		_ = web.Close()
		return err
	}
	serve("web", &http.Server{Handler: limitTime(s.webHandler())}, tls.NewListener(s.limitConns(web, s.knownUser), webTLS))                 //nolint:gosec // serve sets the time-outs
	serve("radio nodes", &http.Server{Handler: limitTime(s.nodeHandler())}, tls.NewListener(s.limitConns(nodes, s.knownNode), s.nodeTLS())) //nolint:gosec // serve sets the time-outs
	wg.Go(func() { s.runCluster(ctx) })
	s.log.Info("control node running", "web", s.cfg.WebAddr, "radioNodes", s.cfg.NodeAddr, "audioPort", s.cfg.MediaPort)

	<-ctx.Done()
	if err := context.Cause(ctx); !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func (s *Server) webTLS() (*tls.Config, error) {
	switch {
	case s.cfg.TLSCert != "":
		cert, err := tls.LoadX509KeyPair(s.cfg.TLSCert, s.cfg.TLSKey)
		if err != nil {
			return nil, err
		}
		return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}, nil
	case len(s.cfg.Domains) > 0:
		m := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(s.cfg.Domains...),
			Cache:      autocert.DirCache(filepath.Join(s.cfg.Dir, "certificates")),
		}
		return &tls.Config{
			MinVersion:     tls.VersionTLS12,
			GetCertificate: m.GetCertificate,
			NextProtos:     []string{"http/1.1", acme.ALPNProto},
		}, nil
	default:
		s.log.Warn("no domain is set, so browsers will warn about the certificate; use this for local tests only")
		cert, err := testCert("localhost")
		if err != nil {
			return nil, err
		}
		return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{*cert}}, nil
	}
}

func (s *Server) housekeeping(ctx context.Context) {
	expire := time.NewTicker(50 * time.Millisecond)
	defer expire.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-expire.C:
			s.hub.Expire()
		case <-s.refresh:
			s.syncHub()
			s.applyState()
		}
	}
}

// syncHub makes the hub's talkgroups and parrots follow the configuration.
func (s *Server) syncHub() {
	st := s.store.State()
	// A talkgroup has one parrot in the whole cluster: the main control node's.
	// The others have one of their own while they are alone.
	parrotHere := s.store.IsMain() || !s.linked()
	exists := func(id string) bool { _, ok := st.Talkgroups[id]; return ok }
	for id, p := range s.parrots {
		if !exists(id) {
			p.leave()
			delete(s.parrots, id)
		}
	}
	s.hub.KeepTalkgroups(exists)
	for _, tg := range st.Talkgroups {
		if err := s.hub.SetTalkgroup(tg.ID, tg.Network, time.Duration(st.TalkLimit(tg.ID))*time.Second); err != nil {
			s.log.Error("could not set up a talkgroup", "talkgroup", tg.Name, "error", err)
			continue
		}
		p, wanted := s.parrots[tg.ID], tg.Parrot && parrotHere
		switch {
		case wanted && p == nil:
			p = newParrot(s.hub, s.log, tg)
			if err := p.join(); err != nil {
				s.log.Error("could not add a parrot", "talkgroup", tg.Name, "error", err)
				continue
			}
			s.parrots[tg.ID] = p
		case !wanted && p != nil:
			p.leave()
			delete(s.parrots, tg.ID)
		}
	}
	for _, l := range s.cluster.list() {
		l.joinTalkgroups(st)
	}
}

// applyState makes open connections follow a configuration change.
func (s *Server) applyState() {
	st := s.store.State()
	s.roleChanged()
	for _, l := range s.cluster.list() {
		poke(l.wake) // to send the change on
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.removed(st) {
		for _, l := range s.radios {
			l.cancel(errRemoved)
		}
		for _, l := range s.nodes {
			l.cancel(errRemoved)
		}
		for b := range s.browsers {
			b.cancel(errRemoved)
		}
		return
	}
	for _, l := range s.radios {
		if err := l.accepts(st); err != nil {
			l.cancel(err)
		}
	}
	for id, l := range s.nodes {
		if !acceptsKey(st, id, l.keyHash) {
			l.cancel(errors.New("this radio node has been replaced"))
			continue
		}
		l.nudge()
	}
	for b := range s.browsers {
		b.stateChanged(st)
	}
}

// audit records who did what. It never blocks audio.
func (s *Server) audit(actor, action, detail string) {
	select {
	case s.audits <- [3]string{actor, action, detail}:
	default:
		s.log.Error("the audit log is falling behind; an entry was only written here",
			"actor", actor, "action", action, "detail", detail)
	}
}

func (s *Server) writeAudits(ctx context.Context) {
	write := func(a [3]string) {
		if err := s.store.Audit(a[0], a[1], a[2]); err != nil {
			s.log.Error("could not write the audit log", "error", err, "actor", a[0], "action", a[1], "detail", a[2])
		}
	}
	for {
		select {
		case a := <-s.audits:
			write(a)
		case <-ctx.Done():
			for len(s.audits) > 0 {
				write(<-s.audits)
			}
			return
		}
	}
}

// nudgeBrowsers tells every browser, and the other control nodes, that some
// state changed.
func (s *Server) nudgeBrowsers() {
	s.mu.Lock()
	for b := range s.browsers {
		b.nudge()
	}
	s.mu.Unlock()
	s.nudgeOthers()
}

func (s *Server) nudgeOthers() {
	for _, l := range s.cluster.list() {
		poke(l.wake)
	}
}
