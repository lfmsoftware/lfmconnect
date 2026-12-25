// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// passkeyDomain is the domain that the cluster's passkeys belong to: the main
// web address. A passkey works on that name and on every name below it, so
// control nodes with such names share the passkeys.
func (s *Server) passkeyDomain() string {
	st := s.store.State()
	// The first control node's name decided it for passkeys that exist.
	for _, u := range st.Users {
		for _, p := range u.Passkeys {
			if st.Manages(u.ID, store.RightClusterManager) {
				return p.Domain
			}
		}
	}
	if len(s.cfg.Domains) > 0 {
		return strings.ToLower(s.cfg.Domains[0])
	}
	return "localhost"
}

func below(name, domain string) bool { return name == domain || strings.HasSuffix(name, "."+domain) }

// ownPage reports whether a host name is one of this control node's own.
func (s *Server) ownPage(host string) bool {
	if len(s.cfg.Domains) == 0 {
		return host == "localhost"
	}
	for _, d := range s.cfg.Domains {
		if strings.EqualFold(host, d) {
			return true
		}
	}
	return false
}

func (s *Server) passkeyWorksHere(domain, clientJSON string) bool {
	host := auth.PasskeyOrigin([]byte(clientJSON))
	return s.ownPage(host) && below(host, domain)
}

// askForPasskey tells the page that the user must sign in with a passkey.
func askForPasskey(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   answerLanguage(w).Text("Use your passkey to open the management page."),
		"passkey": true,
	})
}

const loginPurpose = "sign in"

// passkeyOptions starts a sign-in with a passkey. The answer is the same for
// everybody, so it tells nothing about users.
func (s *Server) passkeyOptions(w http.ResponseWriter, r *http.Request) {
	var req struct{}
	if !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, map[string]any{"challenge": s.challenges.New(loginPurpose, time.Now()), "domain": s.passkeyDomain()})
}

// passkeyLogin signs in with a passkey alone. It is something that the user has,
// and opens only with a PIN, a fingerprint or the like.
func (s *Server) passkeyLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Answer auth.PasskeyAnswer `json:"answer"`
		Device string             `json:"device"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	now, ip := time.Now(), s.clientIP(r)
	key := "passkey|" + networkOf(ip)
	if !s.limiter.Try(now, key) {
		fail(w, http.StatusTooManyRequests, "Too many tries. Wait a while and try again.")
		return
	}
	challenge := s.challenges.Take(req.Answer.ClientData, loginPurpose, now)
	u, p, found := s.store.State().FindPasskey(req.Answer.ID)
	if !found || challenge == nil || u.Disabled || !s.passkeyWorksHere(p.Domain, string(req.Answer.ClientData)) ||
		auth.CheckPasskey(p.Key, p.Domain, challenge, req.Answer) != nil {
		who := nobody
		if found {
			who = u.ID
		}
		s.audit(who, "passkey refused", "from "+ip)
		fail(w, http.StatusUnauthorized, "The passkey was not accepted. Try again, or sign in with your password.")
		return
	}
	s.limiter.Succeeded(key)
	if u.LacksAuthenticator() {
		fail(w, http.StatusForbidden, "You must use an authenticator app. Sign in with your password to set it up.")
		return
	}
	if len(u.InviteHash) > 0 {
		fail(w, http.StatusForbidden, "Open your new invitation link first.")
		return
	}
	s.startSession(w, r, u, req.Device, false, true)
}

func (s *Server) newPasskeyOptions(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct{}
	if !readJSON(w, r, &req) {
		return
	}
	ids := [][]byte{}
	for _, p := range u.Passkeys {
		ids = append(ids, p.ID)
	}
	writeJSON(w, map[string]any{
		"challenge": s.challenges.New("add "+u.ID, time.Now()), "domain": s.passkeyDomain(),
		"cluster": s.store.State().Cluster.Name, "user": []byte(u.ID), "handle": u.Handle, "name": u.Name, "known": ids,
	})
}

// addPasskey saves a new passkey. The first one also needs a one-time code, so
// that an unattended page cannot be used for it. Later ones need a sign-in with
// an earlier one, which needs has checked.
func (s *Server) addPasskey(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		ID         []byte `json:"id"`
		Key        []byte `json:"key"`
		AuthData   []byte `json:"authData"`
		ClientData []byte `json:"clientData"`
		Name       string `json:"name"`
		Code       string `json:"code"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	now := time.Now()
	if len(u.Passkeys) == 0 {
		try := "code|" + u.ID
		if !s.limiter.Try(now, try) {
			fail(w, http.StatusTooManyRequests, "Too many tries. Wait a while and try again.")
			return
		}
		if !s.totp.Check(u.ID, u.TOTPSecret, req.Code, now) {
			fail(w, http.StatusBadRequest, "The one-time code is wrong. Check the time on your phone, wait for a new code and try again.")
			return
		}
		s.limiter.Succeeded(try)
	}
	domain := s.passkeyDomain()
	challenge := s.challenges.Take(req.ClientData, "add "+u.ID, now)
	if challenge == nil || !s.passkeyWorksHere(domain, string(req.ClientData)) ||
		auth.CheckNewPasskey(req.ID, domain, challenge, req.AuthData, req.ClientData) != nil {
		fail(w, http.StatusBadRequest, "The passkey could not be added. Start again.")
		return
	}
	name := cleanText(req.Name)
	if name == "" {
		name = now.Format(time.DateOnly)
	}
	p := store.NewPasskey{User: u.ID, Passkey: store.Passkey{ID: req.ID, Key: req.Key, Domain: domain, Name: name, Added: now.UTC()}}
	before := len(u.Passkeys)
	err := s.store.Commit(u.ID, store.Change{AddPasskey: &p}, func(st *store.State) error {
		if len(st.Users[u.ID].Passkeys) != before {
			return errors.New("your passkeys have just been changed. Start again")
		}
		return nil
	})
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	s.audit(u.ID, "added a passkey", name)
	writeJSON(w, struct{}{})
}

func (s *Server) removePasskey(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		ID []byte `json:"id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	_, p, _ := s.store.State().FindPasskey(req.ID)
	err := s.store.Commit(u.ID, store.Change{RemovePasskey: &store.OldPasskey{User: u.ID, ID: req.ID}}, func(st *store.State) error {
		if len(st.Users[u.ID].Passkeys) == 1 && len(st.Members()) > 1 && st.Manages(u.ID, store.RightClusterManager) {
			return errors.New("a cluster manager needs a passkey while the cluster has several control nodes. Add another one first")
		}
		return nil
	})
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	s.audit(u.ID, "removed a passkey", p.Name)
	writeJSON(w, struct{}{})
}

// ResetPasskeys removes every passkey of a user. It is for somebody who has lost
// all of them, and is run on the server of the main control node.
func (s *Server) ResetPasskeys(handle string) (int, error) {
	defer func() { _ = s.store.Close() }()
	u, ok := s.store.State().FindUser(handle)
	if !ok {
		return 0, errors.New("no such user")
	}
	if !s.store.IsMain() {
		return 0, errors.New("this is only possible on the main control node")
	}
	for _, p := range u.Passkeys {
		if err := s.store.Commit("server", store.Change{RemovePasskey: &store.OldPasskey{User: u.ID, ID: p.ID}}, nil); err != nil {
			return 0, err
		}
	}
	return len(u.Passkeys), s.store.Audit("server", "removed all passkeys", u.Handle)
}

// webAddress is where users open this control node.
func (s *Server) webAddress() string {
	if len(s.cfg.Domains) > 0 {
		return "https://" + strings.ToLower(s.cfg.Domains[0])
	}
	_, port, _ := strings.Cut(s.cfg.WebAddr[strings.LastIndex(s.cfg.WebAddr, ":"):], ":")
	return "https://localhost:" + port
}
