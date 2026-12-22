// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/khuopio/lfmconnect/internal/auth"
	"github.com/khuopio/lfmconnect/internal/link"
	"github.com/khuopio/lfmconnect/internal/store"
)

const (
	inviteLife = 7 * 24 * time.Hour
	enrolLife  = 7 * 24 * time.Hour
)

// Roles are ready-made sets of rights.
var roles = map[string][]store.Right{
	"listener":   {store.RightListen},
	"operator":   {store.RightListen, store.RightTalk},
	"dispatcher": {store.RightListen, store.RightTalk, store.RightChannel},
}

func (s *Server) adminRoutes(mux *http.ServeMux) {
	either := []store.Right{store.RightClusterManager, store.RightRadioNodeManager}
	cluster := []store.Right{store.RightClusterManager}
	radios := []store.Right{store.RightRadioNodeManager}
	mux.HandleFunc("GET /api/admin", s.needs(either, s.adminOverview))
	mux.HandleFunc("POST /api/admin/talkgroups", s.needs(cluster, s.addTalkgroup))
	mux.HandleFunc("POST /api/admin/talkgroups/parrot", s.needs(cluster, s.setParrot))
	mux.HandleFunc("POST /api/admin/users/access", s.needs(cluster, s.setAccess))
	mux.HandleFunc("POST /api/admin/users", s.needs(cluster, s.addUser))
	mux.HandleFunc("POST /api/admin/users/disable", s.needs(cluster, s.disableUser))
	mux.HandleFunc("POST /api/admin/users/invite", s.needs(cluster, s.reinviteUser))
	mux.HandleFunc("POST /api/admin/sessions/end", s.needs(cluster, s.endSignIn))
	mux.HandleFunc("POST /api/admin/radios", s.needs(radios, s.addRadio))
	mux.HandleFunc("POST /api/admin/radios/enrol", s.needs(radios, s.offerEnrolment))
}

type userHandler func(w http.ResponseWriter, r *http.Request, u store.User)

// needs lets a request through only if the user holds one of the rights.
func (s *Server) needs(rights []store.Right, next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, _, ok := s.signedIn(r)
		if !ok {
			fail(w, http.StatusUnauthorized, "Sign in first.")
			return
		}
		st := s.store.State()
		if !slices.ContainsFunc(rights, func(right store.Right) bool { return st.Manages(u.ID, right) }) {
			s.audit(u.ID, "refused management", r.Method+" "+r.URL.Path)
			fail(w, http.StatusForbidden, "You do not have the right to do this.")
			return
		}
		next(w, r, u)
	}
}

func newID() string { return hex.EncodeToString(auth.RandomToken(6)) }

// newUserID returns an ID that names the user's home control node.
func (s *Server) newUserID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand never fails
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b)
	return strings.Join([]string{h[:8], h[8:12], h[12:16], h[16:20], h[20:]}, "-") + "@" + s.cfg.Name
}

type adminUser struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Email    string        `json:"email"`
	Phone    string        `json:"phone"`
	Handle   string        `json:"handle"`
	Callsign string        `json:"callsign"`
	RHA68    string        `json:"rha68Handle"`
	Networks []string      `json:"networks"`
	Grants   []store.Grant `json:"grants"`
	Disabled bool          `json:"disabled"`
	Invited  bool          `json:"invited"`
	Self     bool          `json:"self"`
}

type adminSession struct {
	ID      string    `json:"id"`
	Handle  string    `json:"handle"`
	Device  string    `json:"device"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
	Online  bool      `json:"online"`
	Self    bool      `json:"self"`
}

type adminRadio struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Network   string `json:"network"`
	Talkgroup string `json:"talkgroup"`
	Enrolled  bool   `json:"enrolled"`
	Online    bool   `json:"online"`
	Version   string `json:"version"`
	Driver    string `json:"driver"`
	// Update is the state of an update in progress, or of a failed one.
	Update *link.UpdateStatus `json:"update,omitempty"`
}

// signIns lists the sign-ins that still work, the newest first.
func (s *Server) signIns(r *http.Request) []adminSession {
	_, own, _ := s.signedIn(r)
	online := map[string]bool{}
	s.mu.Lock()
	for b := range s.browsers {
		online[b.session] = true
	}
	s.mu.Unlock()
	users := s.store.State().Users
	list := []adminSession{}
	for _, x := range s.sessions.List() {
		u, ok := users[x.User]
		expires := s.expires(u, x)
		if !ok || u.Disabled || time.Now().After(expires) {
			continue
		}
		list = append(list, adminSession{
			ID: x.ID, Handle: u.Handle, Device: x.Device, Created: x.Created, Expires: expires,
			Online: online[x.ID], Self: x.ID == own.ID,
		})
	}
	slices.SortFunc(list, func(a, b adminSession) int { return b.Created.Compare(a.Created) })
	return list
}

func (s *Server) endSignIn(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	detail := ""
	for _, x := range s.sessions.List() {
		if x.ID == req.ID {
			detail = s.store.State().Users[x.User].Handle + ", " + x.Device
		}
	}
	found, err := s.endSession(req.ID)
	if found {
		s.audit(u.ID, "ended a sign-in", detail)
	}
	switch {
	case err != nil:
		s.log.Error("could not delete a sign-in", "error", err)
		fail(w, http.StatusInternalServerError, "The sign-in has ended, but it could return when the control node restarts. Disable the user to be sure.")
	case !found:
		fail(w, http.StatusNotFound, "This sign-in has already ended.")
	default:
		writeJSON(w, struct{}{})
	}
}

func (s *Server) adminOverview(w http.ResponseWriter, r *http.Request, u store.User) {
	st := s.store.State()
	out := struct {
		ClusterManager bool               `json:"clusterManager"`
		RadioManager   bool               `json:"radioManager"`
		Networks       []string           `json:"networks"`
		Talkgroups     []store.Talkgroup  `json:"talkgroups"`
		Radios         []adminRadio       `json:"radios"`
		Users          []adminUser        `json:"users"`
		Sessions       []adminSession     `json:"sessions"`
		Audit          []store.AuditEntry `json:"audit"`
	}{
		ClusterManager: st.Manages(u.ID, store.RightClusterManager),
		RadioManager:   st.Manages(u.ID, store.RightRadioNodeManager),
		Networks:       store.Networks,
		Talkgroups:     []store.Talkgroup{}, Radios: []adminRadio{}, Users: []adminUser{}, Audit: []store.AuditEntry{},
	}
	for _, t := range st.Talkgroups {
		out.Talkgroups = append(out.Talkgroups, t)
	}
	slices.SortFunc(out.Talkgroups, func(a, b store.Talkgroup) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	for _, r := range st.Radios {
		ar := adminRadio{ID: r.ID, Name: r.Name, Network: r.Network, Talkgroup: st.Talkgroups[r.Talkgroup].Name, Enrolled: len(r.KeyHash) > 0}
		s.mu.Lock()
		l := s.radios[r.ID]
		s.mu.Unlock()
		if l != nil {
			hello, _ := l.snapshot()
			ar.Online, ar.Version, ar.Driver = true, hello.Version, hello.Capabilities.Driver
			ar.Update = l.updating()
		}
		out.Radios = append(out.Radios, ar)
	}
	slices.SortFunc(out.Radios, func(a, b adminRadio) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	if out.ClusterManager {
		out.Sessions = s.signIns(r)
		for _, x := range st.Users {
			out.Users = append(out.Users, adminUser{
				ID: x.ID, Name: x.Name, Email: x.Email, Phone: x.Phone, Handle: x.Handle,
				Callsign: x.Callsign, RHA68: x.RHA68Handle,
				Networks: x.Networks, Grants: x.Grants, Disabled: x.Disabled, Invited: len(x.InviteHash) > 0, Self: x.ID == u.ID,
			})
		}
		slices.SortFunc(out.Users, func(a, b adminUser) int { return strings.Compare(a.Handle, b.Handle) })
		entries, err := s.store.RecentAudit(100)
		if err != nil {
			s.log.Error("could not read the audit log", "error", err)
			fail(w, http.StatusInternalServerError, "The audit log could not be read.")
			return
		}
		for i, e := range entries {
			if x, ok := st.Users[e.Actor]; ok {
				entries[i].Actor = x.Handle
			} else if id, ok := strings.CutPrefix(e.Actor, "radio:"); ok {
				entries[i].Actor = st.Radios[id].Name
			}
		}
		out.Audit = entries
	}
	writeJSON(w, out)
}

// commit saves a management change and records it, or tells the user why not.
func (s *Server) commit(w http.ResponseWriter, u store.User, right store.Right, c store.Change, action, detail string) bool {
	err := s.store.Commit(u.ID, c, func(st *store.State) error {
		if !st.Manages(u.ID, right) {
			return errLostRight
		}
		return nil
	})
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return false
	}
	s.audit(u.ID, action, detail)
	return true
}

var errLostRight = errors.New("you no longer have the right to do this")

func (s *Server) addTalkgroup(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Name    string `json:"name"`
		Network string `json:"network"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	tg := store.Talkgroup{ID: newID(), Name: strings.TrimSpace(req.Name), Network: req.Network}
	if s.commit(w, u, store.RightClusterManager, store.Change{AddTalkgroup: &tg}, "added talkgroup", tg.Name) {
		writeJSON(w, tg)
	}
}

func (s *Server) setParrot(w http.ResponseWriter, r *http.Request, u store.User) {
	var req store.Parrot
	if !readJSON(w, r, &req) {
		return
	}
	action := "removed parrot"
	if req.On {
		action = "added parrot"
	}
	name := s.talkgroupName(req.Talkgroup)
	if s.commit(w, u, store.RightClusterManager, store.Change{SetParrot: &req}, action, name) {
		writeJSON(w, struct{}{})
	}
}

// grants gives every right of a role at one place.
func grants(role, scope string) ([]store.Grant, error) {
	rights, ok := roles[role]
	if !ok {
		return nil, errors.New("choose a role")
	}
	list := make([]store.Grant, 0, len(rights))
	for _, right := range rights {
		list = append(list, store.Grant{Scope: scope, Right: right})
	}
	return list, nil
}

// setAccess changes the network types and talkgroups of an existing user.
func (s *Server) setAccess(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		User        string   `json:"user"`
		Callsign    string   `json:"callsign"`
		RHA68Handle string   `json:"rha68Handle"`
		Networks    []string `json:"networks"`
		Role        string   `json:"role"`
		Scope       string   `json:"scope"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	g, err := grants(req.Role, req.Scope)
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	access := store.Access{
		User: req.User, Callsign: strings.TrimSpace(req.Callsign), RHA68Handle: strings.TrimSpace(req.RHA68Handle),
		Networks: req.Networks, Grants: g,
	}
	detail := s.store.State().Users[req.User].Handle + ": " + req.Role + ", " + strings.Join(req.Networks, ", ")
	if s.commit(w, u, store.RightClusterManager, store.Change{SetAccess: &access}, "changed access", detail) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) addUser(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Name        string   `json:"name"`
		Email       string   `json:"email"`
		Phone       string   `json:"phone"`
		Callsign    string   `json:"callsign"`
		RHA68Handle string   `json:"rha68Handle"`
		Handle      string   `json:"handle"`
		Networks    []string `json:"networks"`
		Role        string   `json:"role"`
		Scope       string   `json:"scope"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	g, err := grants(req.Role, req.Scope)
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	token := auth.RandomToken(32)
	nu := store.User{
		ID: s.newUserID(), Name: strings.TrimSpace(req.Name), Email: strings.TrimSpace(req.Email),
		Phone: strings.TrimSpace(req.Phone), Callsign: strings.TrimSpace(req.Callsign),
		RHA68Handle: strings.TrimSpace(req.RHA68Handle), Handle: strings.TrimSpace(req.Handle),
		Networks: req.Networks, Grants: g, InviteHash: auth.Hash(token), InviteExpires: time.Now().Add(inviteLife).UTC(),
	}
	if s.commit(w, u, store.RightClusterManager, store.Change{AddUser: &nu}, "added user", nu.Handle) {
		writeJSON(w, map[string]string{"invite": base64.RawURLEncoding.EncodeToString(token)})
	}
}

// reinviteUser makes a new invitation for an existing user, because the first
// one was lost or the password was forgotten.
func (s *Server) reinviteUser(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		User string `json:"user"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.User == u.ID {
		fail(w, http.StatusBadRequest, "You cannot reset your own password here.")
		return
	}
	token := auth.RandomToken(32)
	invite := store.Invite{User: req.User, TokenHash: auth.Hash(token), Expires: time.Now().Add(inviteLife).UTC()}
	handle := s.store.State().Users[req.User].Handle
	if s.commit(w, u, store.RightClusterManager, store.Change{Reinvite: &invite}, "made new invitation", handle) {
		if err := s.sessions.EndUser(req.User); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
		writeJSON(w, map[string]string{"invite": base64.RawURLEncoding.EncodeToString(token)})
	}
}

func (s *Server) disableUser(w http.ResponseWriter, r *http.Request, u store.User) {
	var req store.Disable
	if !readJSON(w, r, &req) {
		return
	}
	if req.User == u.ID {
		fail(w, http.StatusBadRequest, "You cannot disable yourself.")
		return
	}
	action := "enabled user"
	if req.Disabled {
		action = "disabled user"
	}
	handle := s.store.State().Users[req.User].Handle
	if s.commit(w, u, store.RightClusterManager, store.Change{SetDisabled: &req}, action, handle) {
		// Otherwise the old sign-ins would work again if the user is enabled.
		if err := s.sessions.EndUser(req.User); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
		writeJSON(w, struct{}{})
	}
}

func (s *Server) addRadio(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Name      string `json:"name"`
		Talkgroup string `json:"talkgroup"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	rd := store.Radio{
		ID: newID(), Name: strings.TrimSpace(req.Name), Talkgroup: req.Talkgroup,
		Network: s.store.State().Talkgroups[req.Talkgroup].Network,
	}
	if s.commit(w, u, store.RightRadioNodeManager, store.Change{AddRadio: &rd}, "added radio", rd.Name) {
		s.makeOffer(w, u, rd)
	}
}

// offerEnrolment makes a new code for an existing radio, which is also how a
// broken or stolen node is replaced: its certificate stops working at once.
func (s *Server) offerEnrolment(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Radio string `json:"radio"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	rd, ok := s.store.State().Radios[req.Radio]
	if !ok {
		fail(w, http.StatusNotFound, "No such radio.")
		return
	}
	s.makeOffer(w, u, rd)
}

func (s *Server) makeOffer(w http.ResponseWriter, u store.User, rd store.Radio) {
	token := auth.RandomToken(32)
	expires := time.Now().Add(enrolLife).UTC()
	offer := store.Offer{Radio: rd.ID, TokenHash: auth.Hash(token), Expires: expires}
	if !s.commit(w, u, store.RightRadioNodeManager, store.Change{OfferEnrolment: &offer}, "made enrolment code", rd.Name) {
		return
	}
	code := link.Enrolment{
		Address: s.cfg.NodeHost, CAHash: s.id.caHash(), RadioID: rd.ID, Token: token, Expires: expires.Unix(),
	}.String()
	writeJSON(w, map[string]any{"radio": rd.Name, "code": code, "qr": qrImage(code), "expires": expires})
}
