// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/lang"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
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
	mux.HandleFunc("POST /api/admin/talkgroups/limit", s.needs(cluster, s.setTalkgroupLimit))
	mux.HandleFunc("POST /api/admin/talkgroups/rename", s.needs(cluster, s.renameTalkgroup))
	mux.HandleFunc("POST /api/admin/talkgroups/remove", s.needs(cluster, s.removeTalkgroup))
	mux.HandleFunc("POST /api/admin/talkgroups/member", s.needs(cluster, s.setMembership))
	mux.HandleFunc("POST /api/admin/users/access", s.needs(cluster, s.setAccess))
	mux.HandleFunc("POST /api/admin/users", s.needs(cluster, s.addUser))
	mux.HandleFunc("POST /api/admin/users/disable", s.needs(cluster, s.disableUser))
	mux.HandleFunc("POST /api/admin/users/invite", s.needs(cluster, s.reinviteUser))
	mux.HandleFunc("POST /api/admin/sessions/end", s.needs(cluster, s.endSignIn))
	mux.HandleFunc("POST /api/admin/radios", s.needs(radios, s.addRadio))
	mux.HandleFunc("POST /api/admin/radios/interface", s.needs(radios, s.setInterface))
	mux.HandleFunc("POST /api/admin/radios/details", s.needs(radios, s.setDetails))
	mux.HandleFunc("POST /api/admin/radios/limit", s.needs(radios, s.setRadioLimit))
	mux.HandleFunc("POST /api/admin/radios/remove", s.needs(radios, s.removeRadio))
	mux.HandleFunc("POST /api/admin/radios/test", s.needs(radios, s.testRadio))
	mux.HandleFunc("POST /api/admin/nodes", s.needs(radios, s.addNode))
	mux.HandleFunc("POST /api/admin/nodes/enrol", s.needs(radios, s.offerEnrolment))
	mux.HandleFunc("POST /api/admin/nodes/remove", s.needs(radios, s.removeNode))
	mux.HandleFunc("POST /api/admin/passkeys/options", s.needs(either, s.newPasskeyOptions))
	mux.HandleFunc("POST /api/admin/passkeys", s.needs(either, s.addPasskey))
	mux.HandleFunc("POST /api/admin/passkeys/remove", s.needs(either, s.removePasskey))
	mux.HandleFunc("POST /api/admin/control/invite", s.needs(cluster, s.inviteControlNode))
	mux.HandleFunc("POST /api/admin/control/cancel", s.needs(cluster, s.cancelControlJoin))
	mux.HandleFunc("POST /api/admin/control/challenge", s.needs(cluster, s.controlChallenge))
	mux.HandleFunc("POST /api/admin/control/approve", s.needs(cluster, s.approveControlNode))
	mux.HandleFunc("POST /api/admin/control/remove", s.needs(cluster, s.removeControlNode))
	mux.HandleFunc("POST /api/admin/control/takeover", s.needs(cluster, s.takeOver))
	mux.HandleFunc("GET /api/admin/nodes/live", s.needs(radios, s.nodeLive))
	mux.HandleFunc("GET /api/admin/nodes/report", s.needs(radios, s.nodeReport))
}

type userHandler func(w http.ResponseWriter, r *http.Request, u store.User)

// needs lets a request through only if the user holds one of the rights.
func (s *Server) needs(rights []store.Right, next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, sess, ok := s.signedIn(r)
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
		if len(u.Passkeys) > 0 && !sess.Strong {
			askForPasskey(w)
			return
		}
		if sess.Moved {
			fail(w, http.StatusForbidden, "Sign out, and sign in on this control node to manage it.")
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

type adminTalkgroup struct {
	store.Talkgroup
	// Members is only for cluster managers.
	Members []store.Member `json:"members,omitempty"`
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
	NotIn    []string      `json:"notIn"`
	Disabled bool          `json:"disabled"`
	Invited  bool          `json:"invited"`
	Self     bool          `json:"self"`
	// Authenticator tells whether the user has set up an authenticator app.
	Authenticator        bool `json:"authenticator"`
	RequireAuthenticator bool `json:"requireAuthenticator"`
}

type viewPasskey struct {
	ID    []byte    `json:"id"`
	Name  string    `json:"name"`
	Added time.Time `json:"added"`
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

// radioChoices is what a manager can choose from in a radio's details.
type radioChoices struct {
	ChannelChanges []radio.Option `json:"channelChanges"`
	Modulations    []radio.Option `json:"modulations"`
	Tones          []int          `json:"tones"`
	// Plans holds the channel plan of a network type, if there is one.
	Plans map[string][]radio.PlanChannel `json:"plans"`
}

// translated returns the choices with their names in another language.
func (c radioChoices) translated(l lang.Language) radioChoices {
	options := func(list []radio.Option) []radio.Option {
		list = slices.Clone(list) // the lists belong to the radio package
		for i := range list {
			list[i].Name = l.Text(list[i].Name)
		}
		return list
	}
	c.ChannelChanges, c.Modulations = options(c.ChannelChanges), options(c.Modulations)
	plans := map[string][]radio.PlanChannel{}
	for network, plan := range c.Plans {
		plan = slices.Clone(plan)
		for i := range plan {
			plan[i].Use = l.Text(plan[i].Use)
		}
		plans[network] = plan
	}
	c.Plans = plans
	return c
}

func (s *Server) adminOverview(w http.ResponseWriter, r *http.Request, u store.User) {
	st, language := s.store.State(), answerLanguage(w)
	out := struct {
		ClusterManager bool               `json:"clusterManager"`
		RadioManager   bool               `json:"radioManager"`
		Networks       []string           `json:"networks"`
		Talkgroups     []adminTalkgroup   `json:"talkgroups"`
		Nodes          []adminNode        `json:"nodes"`
		Profiles       []radio.Profile    `json:"profiles"`
		Choices        radioChoices       `json:"choices"`
		Users          []adminUser        `json:"users"`
		Sessions       []adminSession     `json:"sessions"`
		Audit          []store.AuditEntry `json:"audit"`
		// Control is only for cluster managers.
		Control  *viewCluster  `json:"control,omitempty"`
		Passkeys []viewPasskey `json:"passkeys"`
		// CanChange is false on a control node that is not the main one.
		CanChange bool `json:"canChange"`
	}{
		ClusterManager: st.Manages(u.ID, store.RightClusterManager),
		RadioManager:   st.Manages(u.ID, store.RightRadioNodeManager),
		Networks:       store.Networks,
		Nodes:          s.adminNodes(st),
		Profiles:       slices.Clone(radio.Profiles),
		Choices: radioChoices{
			ChannelChanges: radio.ChannelChanges, Modulations: radio.Modulations, Tones: radio.Tones,
			Plans: map[string][]radio.PlanChannel{store.NetworkRHA68: radio.RHA68Plan},
		}.translated(language),
		Talkgroups: []adminTalkgroup{}, Users: []adminUser{}, Audit: []store.AuditEntry{},
	}
	out.CanChange = s.store.IsMain()
	out.Passkeys = []viewPasskey{}
	for _, p := range u.Passkeys {
		out.Passkeys = append(out.Passkeys, viewPasskey{p.ID, p.Name, p.Added})
	}
	for i := range out.Profiles {
		out.Profiles[i].Name = language.Text(out.Profiles[i].Name)
	}
	for i, n := range out.Nodes {
		out.Nodes[i].Computer = language.Text(n.Computer) // it can be unknown
		translateCards(n.Cards, language)
	}
	for _, t := range st.Talkgroups {
		x := adminTalkgroup{Talkgroup: t}
		if out.ClusterManager {
			x.Members = st.TalkgroupUsers(t.ID)
		}
		out.Talkgroups = append(out.Talkgroups, x)
	}
	slices.SortFunc(out.Talkgroups, func(a, b adminTalkgroup) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	if out.ClusterManager {
		control := s.viewCluster(st)
		control.Problem = language.Text(control.Problem)
		out.Control = &control
		out.Sessions = s.signIns(r)
		for i, x := range out.Sessions {
			if x.Device == webDevice {
				out.Sessions[i].Device = language.Text(webDevice)
			}
		}
		for _, x := range st.Users {
			out.Users = append(out.Users, adminUser{
				ID: x.ID, Name: x.Name, Email: x.Email, Phone: x.Phone, Handle: x.Handle,
				Callsign: x.Callsign, RHA68: x.RHA68Handle,
				Networks: x.Networks, Grants: x.Grants, NotIn: x.NotIn, Disabled: x.Disabled, Invited: len(x.InviteHash) > 0, Self: x.ID == u.ID,
				Authenticator: len(x.TOTPSecret) > 0, RequireAuthenticator: x.MustUseAuthenticator(),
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
			} else if id, ok := strings.CutPrefix(e.Actor, "node:"); ok {
				entries[i].Actor = st.Nodes[id].Name
			} else if name, ok := strings.CutPrefix(e.Actor, link.ControlNamePrefix); ok {
				entries[i].Actor = name
			} else if e.Actor == nobody {
				entries[i].Actor = language.Text(nobody)
			}
			entries[i].Action, entries[i].Detail = language.Event(e.Action, e.Detail)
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

func (s *Server) setTalkgroupLimit(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Talkgroup string `json:"talkgroup"`
		Seconds   int    `json:"seconds"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	detail := fmt.Sprintf("%s: %d seconds", s.talkgroupName(req.Talkgroup), req.Seconds)
	change := store.Change{SetTalkgroupLimit: &store.TalkLimit{ID: req.Talkgroup, Seconds: req.Seconds}}
	if s.commit(w, u, store.RightClusterManager, change, "changed talk time limit", detail) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) renameTalkgroup(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Talkgroup string `json:"talkgroup"`
		Name      string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	change := store.Change{RenameTalkgroup: &store.Rename{ID: req.Talkgroup, Name: strings.TrimSpace(req.Name)}}
	detail := s.talkgroupName(req.Talkgroup) + " → " + change.RenameTalkgroup.Name
	if s.commit(w, u, store.RightClusterManager, change, "renamed talkgroup", detail) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) removeTalkgroup(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Talkgroup string `json:"talkgroup"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name := s.talkgroupName(req.Talkgroup)
	change := store.Change{RemoveTalkgroup: &store.Remove{ID: req.Talkgroup}}
	if s.commit(w, u, store.RightClusterManager, change, "deleted talkgroup", name) {
		writeJSON(w, struct{}{})
	}
}

// setMembership removes a user from one talkgroup, or lets them back.
func (s *Server) setMembership(w http.ResponseWriter, r *http.Request, u store.User) {
	var req store.Membership
	if !readJSON(w, r, &req) {
		return
	}
	action := "removed user from talkgroup"
	if req.Member {
		action = "let user back into talkgroup"
	}
	detail := s.store.State().Users[req.User].Handle + ": " + s.talkgroupName(req.Talkgroup)
	if s.commit(w, u, store.RightClusterManager, store.Change{SetMembership: &req}, action, detail) {
		writeJSON(w, struct{}{})
	}
}

// noScope gives a user no talkgroups.
const noScope = "none"

// grants gives every right of a role at one place.
func grants(role, scope string) ([]store.Grant, error) {
	if scope == noScope {
		return nil, nil
	}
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
		// Missing keeps the rule as it is.
		RequireAuthenticator *bool `json:"requireAuthenticator"`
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
		Networks: req.Networks, Grants: g, RequireAuthenticator: req.RequireAuthenticator,
	}
	before := s.store.State().Users[req.User]
	role := req.Role
	if req.Scope == noScope {
		role = "no talkgroups"
	}
	detail := before.Handle + ": " + role + ", " + strings.Join(req.Networks, ", ")
	if now := req.RequireAuthenticator; now != nil && *now != before.RequireAuthenticator {
		detail += map[bool]string{true: ", authenticator app required", false: ", authenticator app no longer required"}[*now]
	}
	if s.commit(w, u, store.RightClusterManager, store.Change{SetAccess: &access}, "changed access", detail) {
		if s.store.State().Users[req.User].LacksAuthenticator() {
			// Otherwise a sign-in with only a password would work again later.
			if err := s.sessions.EndUser(req.User); err != nil {
				s.log.Error("could not delete a sign-in", "error", err)
			}
		}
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

		RequireAuthenticator bool `json:"requireAuthenticator"`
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
		RequireAuthenticator: req.RequireAuthenticator,
	}
	detail := nu.Handle
	if nu.RequireAuthenticator {
		detail += ", authenticator app required"
	}
	if s.commit(w, u, store.RightClusterManager, store.Change{AddUser: &nu}, "added user", detail) {
		writeJSON(w, map[string]string{"invite": base64.RawURLEncoding.EncodeToString(token)})
	}
}

// reinviteUser makes a new invitation for an existing user, because the first
// one was lost, the password was forgotten or the phone with the authenticator
// app is gone.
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
	if !s.store.IsMain() {
		s.blockUser(w, u, req, handle)
		return
	}
	if s.commit(w, u, store.RightClusterManager, store.Change{SetDisabled: &req}, action, handle) {
		// Otherwise the old sign-ins would work again if the user is enabled.
		if err := s.sessions.EndUser(req.User); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
		writeJSON(w, struct{}{})
	}
}

// blockUser is disableUser on a control node that is not the main one. The block
// works here at once, and everywhere when the main one hears of it.
func (s *Server) blockUser(w http.ResponseWriter, u store.User, req store.Disable, handle string) {
	block, action := func() error { return s.store.BlockUser(req.User, u.ID) }, "blocked user"
	if !req.Disabled {
		block, action = func() error { return s.store.UnblockUser(req.User) }, "unblocked user"
		if _, ok := s.store.Blocked()[req.User]; !ok {
			fail(w, http.StatusConflict, sentence(store.ErrNotMain))
			return
		}
	}
	if err := block(); err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	s.audit(u.ID, action, handle)
	if err := s.sessions.EndUser(req.User); err != nil {
		s.log.Error("could not delete a sign-in", "error", err)
	}
	for _, l := range s.cluster.list() {
		l.tell(link.ClusterMessage{Blocked: s.blockedBy()})
	}
	writeJSON(w, struct{}{})
}
