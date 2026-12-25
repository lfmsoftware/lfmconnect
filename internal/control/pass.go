// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// A user signs in on one control node. While the cluster has several, that one
// gives the page or app a pass from time to time. It is signed by the control
// node, and continues the sign-in on any other one when this one is gone. The
// other one checks everything about the user again from its own copy of the
// configuration.
//
// The page keeps the pass in memory only. A cookie would not do, because each
// control node has its own address.

const (
	passPrefix = "lfmp1."
	// passLife is how long a pass works, which is also how long a user can move
	// to another control node after the first one was lost.
	passLife = 24 * time.Hour
	// passEvery is how often an open page gets a fresh one.
	passEvery = 10 * time.Minute
	// ticketLife is the time between a used pass and the connection.
	ticketLife = 30 * time.Second
	maxTickets = 10_000
)

// pass is what the control node signs.
type pass struct {
	Node     string    `json:"node"`
	Session  string    `json:"session"`
	User     string    `json:"user"`
	Device   string    `json:"device"`
	Phone    bool      `json:"phone,omitempty"`
	Password string    `json:"password"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
}

func passText(body []byte) []byte { return append([]byte("LFMconnect pass\x00"), body...) }

// newPass makes a pass for a sign-in.
func (s *Server) newPass(sess auth.Session) string {
	mark := sess.Password
	if mark == "" { // a sign-in from before there were marks
		mark = auth.PasswordMark(s.store.State().Users[sess.User].PasswordHash)
	}
	body, err := json.Marshal(pass{ //nolint:gosec // Password is only a mark
		Node: s.cfg.Name, Session: sess.ID, User: sess.User, Device: sess.Device, Phone: sess.Phone,
		Password: mark, Created: sess.Created, Expires: time.Now().Add(passLife).UTC(),
	})
	if err != nil {
		panic(err) // plain strings and times always marshal
	}
	enc := base64.RawURLEncoding
	return passPrefix + enc.EncodeToString(body) + "." + enc.EncodeToString(ed25519.Sign(s.id.key, passText(body)))
}

// readPass checks the signature and age of a pass.
func readPass(st *store.State, text string) (pass, bool) {
	var p pass
	rest, ok := strings.CutPrefix(text, passPrefix)
	b, sig, ok2 := strings.Cut(rest, ".")
	body, err := base64.RawURLEncoding.DecodeString(b)
	signature, err2 := base64.RawURLEncoding.DecodeString(sig)
	if !ok || !ok2 || err != nil || err2 != nil || json.Unmarshal(body, &p) != nil {
		return p, false
	}
	n, ok := st.ControlNodes[p.Node]
	if !ok || n.Removed {
		return p, false
	}
	key, err := n.Key()
	return p, err == nil && ed25519.Verify(key, passText(body), signature) && time.Now().Before(p.Expires)
}

// memberOrigin reports whether a web origin belongs to a control node of the
// cluster.
func (s *Server) memberOrigin(o string) bool {
	return slices.ContainsFunc(s.store.State().Members(), func(n store.ControlNode) bool { return strings.EqualFold(n.Web, o) })
}

// memberHosts are the hosts whose pages may connect here with a ticket.
func (s *Server) memberHosts() []string {
	var hosts []string
	for _, n := range s.store.State().Members() {
		if u, err := url.Parse(n.Web); err == nil {
			hosts = append(hosts, u.Host)
		}
	}
	return hosts
}

// usePass continues a sign-in from another control node, and returns a ticket
// for one connection. It neither reads nor sets cookies. A page of another
// control node may call it, and only such a page has the pass.
func (s *Server) usePass(w http.ResponseWriter, r *http.Request) {
	if o := r.Header.Get("Origin"); o != "" {
		if !s.memberOrigin(o) && !strings.EqualFold(o, "https://"+r.Host) {
			fail(w, http.StatusForbidden, "The request could not be read.")
			return
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", o)
		h.Add("Vary", "Origin")
		h.Set("Access-Control-Allow-Headers", "Content-Type")
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var req struct {
		Pass string `json:"pass"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	ip := s.clientIP(r)
	try := "pass|" + networkOf(ip)
	if !s.limiter.Try(time.Now(), try) {
		fail(w, http.StatusTooManyRequests, "Too many tries. Wait a while and try again.")
		return
	}
	p, ok := readPass(s.store.State(), req.Pass)
	if ok {
		s.limiter.Succeeded(try)
	}
	sess := auth.Session{
		ID: p.Session, User: p.User, Device: p.Device, Phone: p.Phone, Created: p.Created, Password: p.Password, Network: networkOf(ip),
	}
	if ok {
		_, ok = s.accepts(sess)
	}
	if ok {
		ended, err := s.store.EndedSessions()
		_, over := ended[p.Session]
		ok = err == nil && !over
	}
	// A sign-in from this control node itself must still be there.
	if ok && p.Node == s.cfg.Name && !s.sessions.Active(p.Session) {
		ok = false
	}
	if !ok {
		fail(w, http.StatusUnauthorized, "Sign in again.")
		return
	}
	moved := !s.sessions.Active(p.Session)
	if err := s.sessions.Adopt(sess); err != nil {
		s.log.Error("could not save a sign-in", "error", err)
		fail(w, http.StatusInternalServerError, "The sign-in could not be saved.")
		return
	}
	if moved {
		s.audit(p.User, "moved here from another control node", p.Node+", "+p.Device+" from "+ip)
	}
	writeJSON(w, map[string]string{"ticket": s.tickets.make(p.Session)})
}

// tickets are for one connection each, because a page of another control node
// cannot use this one's cookie.
type tickets struct {
	mu sync.Mutex
	m  map[string]ticket
}

type ticket struct {
	session string
	until   time.Time
}

func (t *tickets) make(session string) string {
	secret := auth.RandomToken(32)
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = map[string]ticket{}
	}
	for k, x := range t.m {
		if now.After(x.until) || len(t.m) >= maxTickets {
			delete(t.m, k)
		}
	}
	t.m[string(auth.Hash(secret))] = ticket{session, now.Add(ticketLife)}
	return base64.RawURLEncoding.EncodeToString(secret)
}

// use returns the sign-in of a ticket, once.
func (t *tickets) use(text string) (session string, ok bool) {
	secret, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return "", false
	}
	key := string(auth.Hash(secret))
	t.mu.Lock()
	defer t.mu.Unlock()
	x, ok := t.m[key]
	delete(t.m, key)
	return x.session, ok && time.Now().Before(x.until)
}

// connecting returns the user of a request for a live connection, who has the
// cookie or a ticket.
func (s *Server) connecting(r *http.Request) (u store.User, sess auth.Session, hosts []string, ok bool) {
	t := r.URL.Query().Get("ticket")
	if t == "" {
		u, sess, ok = s.signedIn(r)
		return u, sess, nil, ok
	}
	id, ok := s.tickets.use(t)
	if !ok {
		return u, sess, nil, false
	}
	if sess, ok = s.sessions.Find(id); !ok {
		return u, sess, nil, false
	}
	u, ok = s.accepts(sess)
	return u, sess, s.memberHosts(), ok
}

// viewControlNode is a control node as users see it.
type viewControlNode struct {
	Name   string `json:"name"`
	Web    string `json:"web"`
	Self   bool   `json:"self,omitempty"`
	Main   bool   `json:"main,omitempty"`
	Online bool   `json:"online"`
}

// controlNodes lists the cluster's control nodes, the main one first. It is
// empty while there is only one.
func (s *Server) controlNodes(st *store.State) []viewControlNode {
	if len(st.Members()) < 2 {
		return nil
	}
	return s.listControlNodes(st.Members())
}

func (s *Server) listControlNodes(members []store.ControlNode) []viewControlNode {
	online, main := s.elsewhere().Versions, s.mainName()
	list := make([]viewControlNode, 0, len(members))
	for _, n := range members {
		_, up := online[n.Name]
		self := n.Name == s.cfg.Name
		list = append(list, viewControlNode{Name: n.Name, Web: n.Web, Self: self, Main: n.Name == main, Online: up || self})
	}
	return list
}
