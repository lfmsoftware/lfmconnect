// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/store"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

// This file is about control nodes that join and leave the cluster.
//
// A cluster manager makes a join code on the main control node and pastes it on
// the setup page of the new one. The new one connects and proves that it has its
// key. Both pages show the key's fingerprint. When the manager has compared them,
// the manager's passkey signs the new control node's name, key and addresses, and
// the new one gets the log.

// joinLife is how long a join code works.
const joinLife = time.Hour

// pendingJoin is a join code and the control node that uses it.
type pendingJoin struct {
	tokenHash []byte
	expires   time.Time
	// node is empty until a new control node has used the code. Nobody else can
	// use it after that.
	node    store.ControlNode
	version string
	seen    time.Time
}

// takeJoin finds the pending join of a token.
func (s *Server) takeJoin(token []byte) *pendingJoin {
	j := s.cluster.join
	if j == nil || time.Now().After(j.expires) || subtle.ConstantTimeCompare(j.tokenHash, auth.Hash(token)) != 1 {
		return nil
	}
	return j
}

// joinCluster answers a new control node, which asks until it is approved.
func (s *Server) joinCluster(w http.ResponseWriter, r *http.Request) {
	try := "join|" + networkOf(s.clientIP(r))
	if !s.limiter.Try(time.Now(), try) {
		http.Error(w, "too many tries, wait a while", http.StatusTooManyRequests)
		return
	}
	var req link.JoinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	n := store.ControlNode{Name: req.Name, CA: req.CA, Address: req.Address, Web: req.Web}
	st := s.store.State()
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	j := s.takeJoin(req.Token)
	if j == nil || !s.store.IsMain() {
		http.Error(w, "the join code has been used, replaced or has expired", http.StatusForbidden)
		return
	}
	s.limiter.Succeeded(try)
	key, err := n.Key()
	if err != nil || !ed25519.Verify(key, link.JoinProof(req.Token, req.CA), req.Signature) {
		http.Error(w, "the new control node's key is not usable", http.StatusBadRequest)
		return
	}
	if len(j.node.CA) > 0 && !bytes.Equal(j.node.CA, n.CA) {
		http.Error(w, "the join code has been used on another computer", http.StatusForbidden)
		return
	}
	reply := link.JoinReply{Cluster: st.Cluster.Name}
	if m, ok := st.ControlNodes[n.Name]; ok && !m.Removed && bytes.Equal(m.CA, n.CA) {
		reply.Root = s.store.Root()
		if reply.Log, err = s.store.Records(0, maxLog); err != nil {
			s.log.Error("could not read the log", "error", err)
			http.Error(w, "the control node could not read its database", http.StatusInternalServerError)
			return
		}
		writeJSON(w, reply)
		return
	}
	if err := st.CheckNew(n); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	j.node, j.version, j.seen = n, req.Version, time.Now()
	writeJSON(w, reply)
}

// join is the new control node's side. The setup page calls it until it says
// that the control node has been approved.
func (st *setup) join(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	i, err := link.ParseInvitation(req.Code)
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	s, self := st.s, st.s.self()
	reply, err := s.askToJoin(r.Context(), i, self)
	if err != nil {
		s.log.Warn("could not join the cluster", "address", i.Address, "error", err)
		fail(w, http.StatusBadGateway, sentence(err))
		return
	}
	out := map[string]any{"cluster": reply.Cluster, "fingerprint": store.Fingerprint(self.CA), "name": self.Name, "joined": false}
	if len(reply.Log) > 0 {
		if err := s.adoptCluster(i, reply); err != nil {
			s.log.Error("could not join the cluster", "error", err)
			fail(w, http.StatusBadGateway, "The cluster's configuration could not be used. See the control node's log.")
			return
		}
		st.done = true
		s.audit("control:"+self.Name, "joined the cluster", reply.Cluster)
		close(s.founded)
		out["joined"], out["address"] = true, self.Web+"/"
	}
	writeJSON(w, out)
}

func (s *Server) askToJoin(ctx context.Context, i link.Invitation, self store.ControlNode) (link.JoinReply, error) {
	var reply link.JoinReply
	body, err := json.Marshal(link.JoinRequest{
		Token: i.Token, Name: self.Name, CA: self.CA, Address: self.Address, Web: self.Web, Version: version.Version,
		Signature: ed25519.Sign(s.id.key, link.JoinProof(i.Token, self.CA)),
	})
	if err != nil {
		return reply, err
	}
	client := &http.Client{Timeout: time.Minute, Transport: &http.Transport{TLSClientConfig: link.PinnedTLS(i.CAHash, nil)}}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+i.Address+link.JoinPath, bytes.NewReader(body))
	if err != nil {
		return reply, err
	}
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, link.ErrPinned) {
			return reply, link.ErrPinned
		}
		return reply, errors.New("the main control node does not answer. Check that its firewall lets this server connect to the port for radio nodes")
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, 2*maxLog))
	if err != nil {
		return reply, err
	}
	if res.StatusCode != http.StatusOK {
		return reply, errors.New(strings.TrimSpace(string(b)))
	}
	return reply, json.Unmarshal(b, &reply)
}

// adoptCluster takes the log into use, after checking that it leads to a cluster
// whose main control node is the one that made the join code.
func (s *Server) adoptCluster(i link.Invitation, reply link.JoinReply) error {
	state, err := store.Replay(reply.Root, reply.Log)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(state.ControlNodes[state.Main].CA)
	if !bytes.Equal(hash[:], i.CAHash) {
		return errors.New("the configuration comes from another cluster")
	}
	if me := state.ControlNodes[s.cfg.Name]; me.Removed || !bytes.Equal(me.CA, s.id.ca.Raw) {
		return errors.New("the configuration does not have this control node")
	}
	_, err = s.store.Replace(reply.Root, reply.Log)
	return err
}

// viewCluster is the management page's part about control nodes.
type viewCluster struct {
	Self  string `json:"self"`
	Main  string `json:"main"`
	Nodes []struct {
		viewControlNode
		Address     string `json:"address"`
		Version     string `json:"version"`
		Fingerprint string `json:"fingerprint"`
	} `json:"nodes"`
	Join *viewJoin `json:"join,omitempty"`
	// Problem tells why there is no connection to the main control node.
	Problem string `json:"problem,omitempty"`
	// Blocked lists the users who are blocked on this control node only.
	Blocked []string `json:"blocked"`
	// TakenOver is set on a control node that has heard that it is no longer
	// the main one, but has not reached the new one.
	TakenOver bool `json:"takenOver,omitempty"`
}

func approved(st *store.State, n store.ControlNode) bool {
	m, ok := st.ControlNodes[n.Name]
	return ok && bytes.Equal(m.CA, n.CA)
}

type viewJoin struct {
	Name        string    `json:"name,omitempty"`
	Web         string    `json:"web,omitempty"`
	Address     string    `json:"address,omitempty"`
	Version     string    `json:"version,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
	Expires     time.Time `json:"expires"`
}

func (s *Server) viewCluster(st *store.State) viewCluster {
	v := viewCluster{Self: s.cfg.Name, Main: s.mainName(), Blocked: []string{}}
	if v.Main == "" {
		v.Main = s.cfg.Name
	}
	versions := s.elsewhere().Versions
	versions[s.cfg.Name] = version.Version
	members := st.Members()
	if len(members) == 0 {
		members = append(members, s.self())
	}
	list := s.listControlNodes(members)
	for i := range list {
		list[i].Main = list[i].Name == v.Main
	}
	for i, n := range members {
		v.Nodes = append(v.Nodes, struct {
			viewControlNode
			Address     string `json:"address"`
			Version     string `json:"version"`
			Fingerprint string `json:"fingerprint"`
		}{list[i], n.Address, versions[n.Name], store.Fingerprint(n.CA)})
	}
	for user := range s.store.Blocked() {
		v.Blocked = append(v.Blocked, user)
	}
	slices.Sort(v.Blocked)
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	v.TakenOver = s.cluster.newMain != nil
	if !s.store.IsMain() {
		v.Problem = s.cluster.problem
	} else if j := s.cluster.join; j != nil && time.Now().Before(j.expires) && !approved(st, j.node) {
		v.Join = &viewJoin{Expires: j.expires}
		if len(j.node.CA) > 0 && time.Since(j.seen) < time.Minute {
			v.Join = &viewJoin{j.node.Name, j.node.Web, j.node.Address, j.version, store.Fingerprint(j.node.CA), j.expires}
		}
	}
	return v
}

// inviteControlNode makes a join code. The first one also starts the list of
// control nodes, with this one as the main one.
func (s *Server) inviteControlNode(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct{}
	if !readJSON(w, r, &req) {
		return
	}
	if len(u.Passkeys) == 0 {
		fail(w, http.StatusConflict, "Add a passkey for yourself first. It approves the new control node.")
		return
	}
	if len(s.store.State().ControlNodes) == 0 {
		self := s.self()
		if !s.commit(w, u, store.RightClusterManager, store.Change{StartControlNodes: &self}, "became the main control node", self.Name) {
			return
		}
	}
	if !s.store.IsMain() {
		fail(w, http.StatusConflict, sentence(store.ErrNotMain))
		return
	}
	token, expires := auth.RandomToken(32), time.Now().Add(joinLife)
	s.cluster.mu.Lock()
	s.cluster.join = &pendingJoin{tokenHash: auth.Hash(token), expires: expires}
	s.cluster.mu.Unlock()
	s.audit(u.ID, "made join code", "")
	writeJSON(w, map[string]any{
		"code":    link.Invitation{Address: s.cfg.NodeHost, CAHash: s.id.caHash(), Token: token, Expires: expires.Unix()}.String(),
		"expires": expires,
	})
}

func (s *Server) cancelControlJoin(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct{}
	if !readJSON(w, r, &req) {
		return
	}
	s.cluster.mu.Lock()
	s.cluster.join = nil
	s.cluster.mu.Unlock()
	s.audit(u.ID, "cancelled join code", "")
	writeJSON(w, struct{}{})
}

// waitingNode returns the control node that waits for approval, if its
// fingerprint is the one that the manager saw.
func (s *Server) waitingNode(fingerprint string) (store.ControlNode, bool) {
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	j := s.cluster.join
	if j == nil || time.Now().After(j.expires) || len(j.node.CA) == 0 || store.Fingerprint(j.node.CA) != fingerprint {
		return store.ControlNode{}, false
	}
	return j.node, true
}

// controlChallenge returns what the manager's passkey or the recovery key has
// to sign.
func (s *Server) controlChallenge(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		// One of these is set.
		Approve  string `json:"approve"` // the fingerprint of the new control node
		Remove   string `json:"remove"`  // the name of the control node
		TakeOver bool   `json:"takeOver"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	st := s.store.State()
	var challenge []byte
	switch {
	case req.TakeOver:
		me, ok := st.ControlNodes[s.cfg.Name]
		if !ok || s.store.IsMain() {
			fail(w, http.StatusConflict, "This is already the main control node.")
			return
		}
		term := s.nextTerm(st)
		writeJSON(w, map[string]any{"statement": store.TakeoverStatement(me, term), "term": term})
		return
	case req.Approve != "":
		n, ok := s.waitingNode(req.Approve)
		if !ok {
			fail(w, http.StatusConflict, sentence(errNotWaiting))
			return
		}
		challenge = store.JoinChallenge(st.Cluster, n)
	default:
		n, ok := st.ControlNodes[req.Remove]
		if !ok || n.Removed {
			fail(w, http.StatusNotFound, "No such control node.")
			return
		}
		challenge = store.LeaveChallenge(st.Cluster, n)
	}
	ids := [][]byte{}
	for _, p := range u.Passkeys {
		ids = append(ids, p.ID)
	}
	writeJSON(w, map[string]any{"challenge": challenge, "domain": s.passkeyDomain(), "known": ids})
}

var errNotWaiting = errors.New("the new control node is no longer waiting. Make a new join code")

// nextTerm numbers a takeover from here. It is above every one that this
// control node has heard of.
func (s *Server) nextTerm(st *store.State) int {
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	term := st.Term
	if s.cluster.newMain != nil {
		term = max(term, s.cluster.newMain.Term)
	}
	return term + 1
}

func (s *Server) approveControlNode(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Fingerprint string             `json:"fingerprint"`
		Answer      auth.PasskeyAnswer `json:"answer"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	n, ok := s.waitingNode(req.Fingerprint)
	if !ok {
		fail(w, http.StatusConflict, sentence(errNotWaiting))
		return
	}
	change := store.Change{AddControlNode: &store.ControlJoin{Node: n, Approval: store.Approval{User: u.ID, Answer: req.Answer}}}
	if s.commit(w, u, store.RightClusterManager, change, "added control node", n.Name) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) removeControlNode(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Name   string             `json:"name"`
		Answer auth.PasskeyAnswer `json:"answer"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	change := store.Change{RemoveControlNode: &store.ControlLeave{Name: req.Name, Approval: store.Approval{User: u.ID, Answer: req.Answer}}}
	if s.commit(w, u, store.RightClusterManager, change, "removed control node", req.Name) {
		writeJSON(w, struct{}{})
	}
}

// takeOver makes this control node the main one. The recovery key's signature
// was made in the browser, like when the cluster was founded.
func (s *Server) takeOver(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Term      int    `json:"term"`
		Signature []byte `json:"signature"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	change := store.Change{TakeOver: &store.Takeover{Name: s.cfg.Name, Term: req.Term, Signature: req.Signature}}
	err := s.store.Commit(u.ID, change, func(st *store.State) error {
		if st.Main == s.cfg.Name && s.mainName() == s.cfg.Name {
			return errors.New("this is already the main control node")
		}
		return nil
	})
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	s.cluster.mu.Lock()
	s.cluster.newMain = nil
	s.cluster.mu.Unlock()
	s.log.Warn("this is the main control node now", "term", req.Term)
	s.audit(u.ID, "took over as the main control node", s.cfg.Name)
	for user, b := range s.store.Blocked() {
		s.disableBlocked(s.cfg.Name, map[string]string{user: b.By})
		if err := s.store.UnblockUser(user); err != nil {
			s.log.Error("could not end a block", "error", fmt.Errorf("user %s: %w", user, err))
		}
	}
	s.roleChanged()
	writeJSON(w, struct{}{})
}

// nodeClients returns the certificate authorities whose certificates the port
// for radio nodes accepts: those of every control node that is or has been in
// the cluster. What a certificate is good for is checked later.
func (s *Server) nodeClients() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(s.id.ca)
	for _, n := range s.store.State().ControlNodes {
		if ca, err := x509.ParseCertificate(n.CA); err == nil {
			pool.AddCert(ca)
		}
	}
	return pool
}

// controlCert makes the certificate that this control node shows to others.
func (id *identity) controlCert(name string) (*tls.Certificate, error) {
	return id.leaf(link.ControlNamePrefix+name, x509.ExtKeyUsageClientAuth)
}
