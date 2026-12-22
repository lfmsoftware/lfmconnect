// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// setup is the wizard that founds a cluster. The steps are always in this
// order: the first cluster manager, the master recovery key, and a test of
// that key. Nothing is saved until all three have succeeded.
//
// The recovery key is made in the founder's browser. The control node only
// ever gets its public half.
type setup struct {
	s     *Server
	token string

	mu        sync.Mutex
	pending   *store.Founded
	challenge []byte
	done      bool
}

func (s *Server) runSetup(ctx context.Context) error {
	lc := net.ListenConfig{}
	l, err := lc.Listen(ctx, "tcp", s.cfg.SetupAddr)
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	st := &setup{s: s, token: base64.RawURLEncoding.EncodeToString(auth.RandomToken(24))}
	mux := http.NewServeMux()
	mux.Handle("GET /", staticFiles("setup.html"))
	mux.HandleFunc("POST /api/setup/manager", st.guard(st.manager))
	mux.HandleFunc("POST /api/setup/recovery", st.guard(st.recovery))
	mux.HandleFunc("POST /api/setup/finish", st.guard(st.finish))
	srv := &http.Server{
		Handler:           secureHeaders(http.NewCrossOriginProtection().Handler(mux)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()

	_, port, _ := net.SplitHostPort(l.Addr().String())
	s.log.Info("this control node is not set up yet; open the one-time link in a browser on this computer, or through an SSH tunnel",
		"link", "http://localhost:"+port+"/#"+st.token)

	select {
	case <-ctx.Done():
		_ = srv.Close()
		return nil
	case err := <-failed:
		return fmt.Errorf("setup: %w", err)
	case <-s.founded:
	}
	// Let the wizard's last answer reach the browser.
	stop, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(stop); err != nil {
		_ = srv.Close()
	}
	return nil
}

func (st *setup) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Setup-Token")), []byte(st.token)) != 1 {
			fail(w, http.StatusForbidden, "This setup link is not valid. Use the newest link from the control node's log.")
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		if st.done {
			fail(w, http.StatusConflict, "This control node is already set up.")
			return
		}
		next(w, r)
	}
}

func (st *setup) manager(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cluster     string   `json:"cluster"`
		Name        string   `json:"name"`
		Email       string   `json:"email"`
		Phone       string   `json:"phone"`
		Callsign    string   `json:"callsign"`
		RHA68Handle string   `json:"rha68Handle"`
		Handle      string   `json:"handle"`
		Password    string   `json:"password"`
		Networks    []string `json:"networks"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Cluster) == "" {
		fail(w, http.StatusBadRequest, "The cluster needs a name.")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	u := store.User{
		ID: st.s.newUserID(), Name: strings.TrimSpace(req.Name), Email: strings.TrimSpace(req.Email),
		Phone: strings.TrimSpace(req.Phone), Callsign: strings.TrimSpace(req.Callsign),
		RHA68Handle: strings.TrimSpace(req.RHA68Handle), Handle: strings.TrimSpace(req.Handle),
		PasswordHash: hash, TOTPSecret: auth.RandomToken(20), Networks: req.Networks,
	}
	for _, right := range []store.Right{
		store.RightClusterManager, store.RightRadioNodeManager, store.RightListen, store.RightTalk, store.RightChannel,
	} {
		u.Grants = append(u.Grants, store.Grant{Scope: store.ScopeCluster, Right: right})
	}
	if err := u.Validate(); err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	st.pending = &store.Founded{Cluster: store.Cluster{Name: strings.TrimSpace(req.Cluster)}, Manager: u}
	st.challenge = nil
	link := auth.TOTPURL(st.pending.Cluster.Name, u.Handle, u.TOTPSecret)
	writeJSON(w, map[string]string{
		"qr":     qrImage(link),
		"secret": base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(u.TOTPSecret),
	})
}

func (st *setup) recovery(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PublicKey []byte `json:"publicKey"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if st.pending == nil {
		fail(w, http.StatusConflict, "Create the cluster manager first.")
		return
	}
	if len(req.PublicKey) != ed25519.PublicKeySize {
		fail(w, http.StatusBadRequest, "The recovery key is not usable.")
		return
	}
	st.pending.Cluster.RecoveryKey = slices.Clone(req.PublicKey)
	st.challenge = append([]byte("LFMconnect recovery key test\x00"), auth.RandomToken(32)...)
	writeJSON(w, map[string][]byte{"challenge": st.challenge})
}

func (st *setup) finish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Signature []byte `json:"signature"`
		Code      string `json:"code"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if st.pending == nil || st.challenge == nil {
		fail(w, http.StatusConflict, "Make the recovery key first.")
		return
	}
	if !ed25519.Verify(st.pending.Cluster.RecoveryKey, st.challenge, req.Signature) {
		fail(w, http.StatusBadRequest, "These parts do not make the recovery key. Check them and try again.")
		return
	}
	m := st.pending.Manager
	if !st.s.totp.Check(m.ID, m.TOTPSecret, req.Code, time.Now()) {
		fail(w, http.StatusBadRequest, "The one-time code is wrong. Check the time on your phone, wait for a new code and try again.")
		return
	}
	if err := st.s.store.Commit(m.ID, store.Change{Founded: st.pending}, nil); err != nil {
		st.s.log.Error("could not found the cluster", "error", err)
		fail(w, http.StatusInternalServerError, "The cluster could not be saved.")
		return
	}
	st.done = true
	st.s.audit(m.ID, "founded the cluster", st.pending.Cluster.Name)
	close(st.s.founded)
	address := ""
	if len(st.s.cfg.Domains) > 0 {
		address = "https://" + st.s.cfg.Domains[0] + "/"
	}
	writeJSON(w, map[string]string{"address": address})
}
