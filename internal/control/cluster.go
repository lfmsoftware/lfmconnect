// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/store"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

const (
	// changesBatch is how much of the log goes in one message.
	changesBatch = 256 << 10
	// retryLink is the pause before a control node connects again. It grows to
	// maxRetryLink while the main control node cannot be reached.
	retryLink    = time.Second
	maxRetryLink = 10 * time.Second
	// announceEvery is how often a control node that has taken over looks for
	// control nodes that do not know it yet.
	announceEvery = 30 * time.Second
	// maxLog limits what a control node reads as the cluster's whole log.
	maxLog = 512 << 20
)

// cluster is what a control node knows about the others right now.
type cluster struct {
	mu    sync.Mutex
	links map[string]*controlLink // by the other control node's name
	join  *pendingJoin            // on the main control node
	// newMain is the takeover that another control node has announced, until its
	// log has been copied.
	newMain *link.Takeover
	// problem tells why there is no connection to the main control node.
	problem string
	role    string        // for roleChanged
	changed chan struct{} // ends a pause of runCluster
}

func (c *cluster) list() []*controlLink {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Collect(maps.Values(c.links))
}

func (c *cluster) setProblem(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.problem = ""
	if err != nil {
		c.problem = err.Error()
	}
}

// otherMembers returns the control nodes of the cluster beside this one.
func (s *Server) otherMembers() []store.ControlNode {
	return slices.DeleteFunc(s.store.State().Members(), func(n store.ControlNode) bool { return n.Name == s.cfg.Name })
}

// removed reports whether this control node has been removed from its cluster.
func (s *Server) removed(st *store.State) bool { return st.ControlNodes[s.cfg.Name].Removed }

var errRemoved = errors.New("the control node has been removed from the cluster")

// self describes this control node to the others.
func (s *Server) self() store.ControlNode {
	return store.ControlNode{Name: s.cfg.Name, CA: s.id.ca.Raw, Address: s.cfg.NodeHost, Web: s.webAddress()}
}

// linked reports whether the control nodes that this one connects to are
// reachable: the main one, or on the main one any other.
func (s *Server) linked() bool {
	return slices.ContainsFunc(s.cluster.list(), (*controlLink).isUp)
}

// mainName is the control node to follow.
func (s *Server) mainName() string {
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	if s.cluster.newMain != nil {
		return s.cluster.newMain.Name
	}
	return s.store.State().Main
}

// runCluster keeps this control node connected to the main one, or tells the
// others that this is the main one.
func (s *Server) runCluster(ctx context.Context) {
	wait := retryLink
	for ctx.Err() == nil {
		pause := announceEvery
		if s.store.IsMain() {
			s.announceTakeover(ctx)
		} else {
			start := time.Now()
			err := s.followMain(ctx)
			s.cluster.setProblem(err)
			if time.Since(start) > maxRetryLink {
				wait = retryLink
			}
			s.log.Warn("not connected to the main control node", "why", err, "retryIn", wait)
			pause = wait
			wait = min(2*wait, maxRetryLink)
		}
		select {
		case <-ctx.Done():
		case <-time.After(pause):
		case <-s.cluster.changed:
			wait = retryLink
		}
	}
}

// clientTo returns an HTTP client that accepts only this one control node. The
// certificate that it shows is signed by this control node's own authority.
func (s *Server) clientTo(n store.ControlNode) (*http.Client, error) {
	ca, err := x509.ParseCertificate(n.CA)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	cert, err := s.id.controlCert(s.cfg.Name)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		MinVersion: tls.VersionTLS13, ServerName: link.ServerName, RootCAs: pool, Certificates: []tls.Certificate{*cert},
	}}}, nil
}

// followMain connects to the main control node and stays connected.
func (s *Server) followMain(ctx context.Context) error {
	name := s.mainName()
	n, ok := s.store.State().ControlNodes[name]
	if !ok || name == s.cfg.Name {
		return errors.New("the main control node is not known")
	}
	client, err := s.clientTo(n)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	dctx, stop := context.WithTimeout(ctx, 10*time.Second)
	conn, res, err := websocket.Dial(dctx, "wss://"+n.Address+link.ClusterPath, &websocket.DialOptions{HTTPClient: client}) //nolint:bodyclose // the library closes it
	stop()
	if err != nil {
		if res != nil && res.StatusCode != http.StatusSwitchingProtocols && res.Body != nil {
			if b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<10)); len(b) > 0 {
				return errors.New(strings.TrimSpace(string(b)))
			}
		}
		s.log.Debug("could not reach the main control node", "address", n.Address, "error", err)
		return errors.New("it does not answer")
	}
	return s.runLink(ctx, conn, n.Name, true)
}

// serveControl accepts another control node.
func (s *Server) serveControl(w http.ResponseWriter, r *http.Request) {
	n, ok := s.controlNodeOf(r)
	if !ok {
		http.Error(w, "this control node is not a member of the cluster", http.StatusForbidden)
		return
	}
	if !s.store.IsMain() {
		http.Error(w, "this is not the main control node", http.StatusConflict)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	if err := s.runLink(r.Context(), conn, n.Name, false); err != nil {
		s.log.Warn("control node disconnected", "controlNode", n.Name, "why", err)
	}
}

// controlNodeOf returns the control node that a request comes from. Its
// certificate must come from its own authority, so that one control node cannot
// pose as another.
func (s *Server) controlNodeOf(r *http.Request) (store.ControlNode, bool) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
		return store.ControlNode{}, false
	}
	name, ok := strings.CutPrefix(r.TLS.PeerCertificates[0].Subject.CommonName, link.ControlNamePrefix)
	n, known := s.store.State().ControlNodes[name]
	if !ok || !known {
		return store.ControlNode{}, false
	}
	for _, chain := range r.TLS.VerifiedChains {
		if bytes.Equal(chain[len(chain)-1].Raw, n.CA) {
			return n, true
		}
	}
	return store.ControlNode{}, false
}

// runLink copies what is missing from the log and then shares the traffic.
func (s *Server) runLink(ctx context.Context, conn *websocket.Conn, name string, toMain bool) error {
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxClusterMessage)
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	l := newControlLink(s, name, toMain, conn, cancel)

	if toMain {
		seq, hash := s.store.Position()
		hello := link.ClusterHello{Version: version.Version, LogPosition: link.LogPosition{Seq: seq, Hash: hash}}
		if err := l.send(ctx, link.ClusterMessage{Hello: &hello}); err != nil {
			return err
		}
	} else {
		if err := l.welcome(ctx); err != nil {
			return err
		}
		if err := l.sendChanges(ctx); err != nil {
			return err
		}
	}

	s.cluster.mu.Lock()
	if old := s.cluster.links[name]; old != nil {
		old.cancel(errors.New("the control node connected again"))
	}
	s.cluster.links[name] = l
	s.cluster.mu.Unlock()
	s.cluster.setProblem(nil)
	s.log.Info("connected to another control node", "controlNode", name)
	defer func() {
		l.leave()
		s.cluster.mu.Lock()
		if s.cluster.links[name] == l {
			delete(s.cluster.links, name)
		}
		s.cluster.mu.Unlock()
		s.refreshNow() // a parrot may have to come back
		s.nudgeBrowsers()
	}()
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel(nil)
	ended, err := s.store.EndedSessions()
	if err != nil {
		return err
	}
	l.tell(link.ClusterMessage{Ended: ended})
	if toMain {
		l.tell(link.ClusterMessage{Blocked: s.blockedBy()})
	}
	l.joinTalkgroups(s.store.State())
	start := sync.OnceFunc(func() {
		wg.Go(func() { cancel(l.writeNews(ctx)) })
		wg.Go(func() { cancel(l.writeLive(ctx)) })
	})
	if !toMain {
		start()
	}
	for {
		m, speech, err := l.read(ctx)
		if err != nil {
			if cause := context.Cause(ctx); cause != nil {
				err = cause
			}
			return err
		}
		switch {
		case speech != nil:
			l.heardSpeech(speech)
		case m.Changes != nil && toMain:
			if err := l.copyChanges(*m.Changes); err != nil {
				return err
			}
			if m.Changes.Done {
				start() // the talkgroups and users are the same now
			}
		case m.Want != nil && toMain:
			if err := l.answerWant(ctx, *m.Want); err != nil {
				return err
			}
		case m.Live != nil:
			l.heard(*m.Live)
		case m.Presence != nil:
			l.mu.Lock()
			l.presence = *m.Presence
			l.mu.Unlock()
			s.nudgeBrowsers()
		case m.Channel != nil:
			s.remoteChannel(ctx, *m.Channel)
		case m.Ended != nil:
			s.endedElsewhere(m.Ended)
		case m.Blocked != nil && !toMain:
			s.disableBlocked(name, m.Blocked)
		}
	}
}

// read returns the next message, or speech.
func (l *controlLink) read(ctx context.Context) (m link.ClusterMessage, speech []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	kind, b, err := l.conn.Read(ctx)
	if err != nil {
		return m, nil, err
	}
	if kind == websocket.MessageBinary {
		return m, append([]byte{}, b...), nil
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, nil, fmt.Errorf("unreadable message: %w", err)
	}
	return m, nil, nil
}

// welcome finds out which changes the other control node has.
func (l *controlLink) welcome(ctx context.Context) error {
	m, _, err := l.read(ctx)
	if err != nil {
		return err
	}
	if m.Hello == nil {
		return errors.New("the control node did not introduce itself")
	}
	s := l.s
	has, err := s.store.Has(m.Hello.Seq, m.Hello.Hash)
	if err != nil {
		return err
	}
	if has {
		l.sent = m.Hello.Seq
		return nil
	}
	seq, hash := s.store.Position()
	if m.Hello.Seq > seq {
		// This database may be an older copy that was put back. The other
		// control node then has the changes that are missing here.
		if err := l.send(ctx, link.ClusterMessage{Want: &link.LogPosition{Seq: seq, Hash: hash}}); err != nil {
			return err
		}
		found := false
		for {
			m, _, err := l.read(ctx)
			if err != nil {
				return err
			}
			if m.Changes == nil {
				continue
			}
			if len(m.Changes.Records) > 0 {
				found = true
				if err := s.store.Append(m.Changes.Records); err != nil {
					return err
				}
			}
			if m.Changes.Done {
				break
			}
		}
		if found {
			s.log.Warn("got newer changes back from another control node", "controlNode", l.name)
			s.audit("control:"+l.name, "returned newer changes", "")
			if !s.store.IsMain() {
				return errors.New("another control node has taken over")
			}
			l.sent, _ = s.store.Position()
			return nil
		}
	}
	// Both have changes that the other one does not have.
	records, err := s.store.Records(0, maxLog)
	if err != nil {
		return err
	}
	for i, batch := range batches(records) {
		c := link.Changes{Records: batch}
		if i == 0 {
			c.Root = s.store.Root()
		}
		if err := l.send(ctx, link.ClusterMessage{Changes: &c}); err != nil {
			return err
		}
	}
	if err := l.send(ctx, link.ClusterMessage{Changes: &link.Changes{Replace: true}}); err != nil {
		return err
	}
	l.sent = uint64(len(records))
	return nil
}

func batches(records [][]byte) [][][]byte {
	var list [][][]byte
	size := 0
	for i, r := range records {
		if i == 0 || size+len(r) > changesBatch {
			list, size = append(list, nil), 0
		}
		size += len(r)
		list[len(list)-1] = append(list[len(list)-1], r)
	}
	return list
}

// answerWant sends the changes after a place in the log, if this control node
// has that place too.
func (l *controlLink) answerWant(ctx context.Context, at link.LogPosition) error {
	has, err := l.s.store.Has(at.Seq, at.Hash)
	if err != nil {
		return err
	}
	if has {
		records, err := l.s.store.Records(at.Seq, maxLog)
		if err != nil {
			return err
		}
		for _, batch := range batches(records) {
			if err := l.send(ctx, link.ClusterMessage{Changes: &link.Changes{Records: batch}}); err != nil {
				return err
			}
		}
	}
	return l.send(ctx, link.ClusterMessage{Changes: &link.Changes{Done: true}})
}

// copyChanges takes over changes from the main control node.
func (l *controlLink) copyChanges(c link.Changes) error {
	s := l.s
	switch {
	case c.Root != nil:
		l.newRoot, l.newLog = c.Root, c.Records
		return nil
	case c.Replace:
		lost, err := s.store.Replace(l.newRoot, l.newLog)
		l.newRoot, l.newLog = nil, nil
		if err != nil {
			return err
		}
		if lost > 0 {
			s.log.Warn("changes that only this control node had are no longer in use", "changes", lost)
			s.audit("control:"+s.cfg.Name, "gave up own changes", fmt.Sprintf("%d", lost))
		}
	case l.newRoot != nil:
		l.newLog = append(l.newLog, c.Records...)
		return nil
	default:
		if err := s.store.Append(c.Records); err != nil {
			return fmt.Errorf("a change cannot be used, so this control node may need a newer version of LFMconnect: %w", err)
		}
	}
	s.cluster.mu.Lock()
	defer s.cluster.mu.Unlock()
	if s.cluster.newMain != nil && s.store.State().Term >= s.cluster.newMain.Term {
		s.cluster.newMain = nil
	}
	return nil
}

// sendChanges sends what is new in the log.
func (l *controlLink) sendChanges(ctx context.Context) error {
	for {
		records, err := l.s.store.Records(l.sent, changesBatch)
		if err != nil {
			return err
		}
		if len(records) == 0 && l.told {
			return nil
		}
		l.told = len(records) == 0
		if err := l.send(ctx, link.ClusterMessage{Changes: &link.Changes{Records: records, Done: l.told}}); err != nil {
			return err
		}
		l.sent += uint64(len(records))
		if l.told {
			return nil
		}
	}
}

// writeNews tells the other control node about changes in the configuration, as
// the main control node, and about what is connected here.
func (l *controlLink) writeNews(ctx context.Context) error {
	var before []byte
	for {
		if !l.toMain {
			if err := l.sendChanges(ctx); err != nil {
				return err
			}
			if l.s.store.State().ControlNodes[l.name].Removed {
				return errRemoved
			}
		}
		p := l.s.presenceFor(l)
		b, err := json.Marshal(link.ClusterMessage{Presence: &p})
		if err != nil {
			return err
		}
		if !bytes.Equal(b, before) {
			before = b
			if err := l.sendBytes(ctx, websocket.MessageText, b); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m := <-l.out:
			if err := l.send(ctx, m); err != nil {
				return err
			}
		case <-l.wake:
			// Several things often change together.
			select {
			case <-ctx.Done():
			case <-time.After(20 * time.Millisecond):
			}
		}
	}
}

// tell sends one message without waiting for it.
func (l *controlLink) tell(m link.ClusterMessage) {
	select {
	case l.out <- m:
	default:
		l.cancel(errors.New("the connection to the control node is stuck"))
	}
}

// presenceFor lists what is connected to this control node, and on the main one
// also what is connected to the others, except to the one that is told.
func (s *Server) presenceFor(l *controlLink) link.Presence {
	p := link.Presence{
		Terminals: []link.Terminal{}, Radios: []link.RadioPresence{}, Nodes: []link.NodePresence{},
		Versions: map[string]string{s.cfg.Name: version.Version},
	}
	s.mu.Lock()
	for b := range s.browsers {
		b.mu.Lock()
		p.Terminals = append(p.Terminals, link.Terminal{ID: b.public, Member: s.global(b.id), User: b.user.ID, Place: b.place})
		b.mu.Unlock()
	}
	for id, r := range s.radios {
		hello, status := r.snapshot()
		m := r.udp()
		p.Radios = append(p.Radios, link.RadioPresence{
			ID: id, Control: s.cfg.Name, Status: status, Channels: hello.Capabilities.Channels, MaxTX: hello.MaxTX,
			Muted: r.muted.Load(), UDP: m != nil && m.path.Up(),
		})
	}
	for id, n := range s.nodes {
		p.Nodes = append(p.Nodes, link.NodePresence{ID: id, Control: s.cfg.Name, State: n.snapshot()})
	}
	s.mu.Unlock()
	if !l.toMain {
		for _, o := range s.cluster.list() {
			if o != l && o.isUp() {
				p.Add(o.seen())
			}
		}
	}
	p.Sort()
	return p
}

// seen returns what is connected on the other side.
func (l *controlLink) seen() link.Presence {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.presence
}

// elsewhere returns everything that is connected to other control nodes.
func (s *Server) elsewhere() link.Presence {
	p := link.Presence{Versions: map[string]string{}}
	for _, l := range s.cluster.list() {
		if l.isUp() {
			p.Add(l.seen())
		}
	}
	return p
}

// remoteRadio finds a radio that is connected to another control node, and the
// link that leads there.
func (s *Server) remoteRadio(id string) (link.RadioPresence, *controlLink, bool) {
	for _, l := range s.cluster.list() {
		if !l.isUp() {
			continue
		}
		for _, r := range l.seen().Radios {
			if r.ID == id {
				return r, l, true
			}
		}
	}
	return link.RadioPresence{}, nil, false
}

// remoteChannel changes a channel for a user of another control node.
func (s *Server) remoteChannel(ctx context.Context, c link.ChannelRequest) {
	st := s.store.State()
	if u, ok := st.Users[c.User]; !ok || u.Disabled || !st.CanRadio(c.User, store.RightChannel, c.Radio) {
		return
	}
	if err := s.setChannel(ctx, c.User, c.Radio, c.Channel); err != nil {
		s.log.Warn("could not change a channel for a user on another control node", "radio", st.Radios[c.Radio].Name, "error", err)
	}
}

// endedElsewhere ends sign-ins that have ended on another control node.
func (s *Server) endedElsewhere(ended map[string]time.Time) {
	known, err := s.store.EndedSessions()
	if err != nil {
		s.log.Error("could not read the ended sign-ins", "error", err)
		return
	}
	for id, at := range ended {
		if _, ok := known[id]; ok {
			continue
		}
		if err := s.store.EndSession(id, at); err != nil {
			s.log.Error("could not save an ended sign-in", "error", err)
		}
		if _, err := s.dropSession(id); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
		s.tellEnded(id, at)
	}
}

// tellEnded tells the other control nodes that a sign-in has ended. Those that
// know it already do not pass it on.
func (s *Server) tellEnded(id string, at time.Time) {
	for _, l := range s.cluster.list() {
		l.tell(link.ClusterMessage{Ended: map[string]time.Time{id: at}})
	}
}

// blockedBy lists the users who are blocked here only, and who blocked them.
func (s *Server) blockedBy() map[string]string {
	m := map[string]string{}
	for user, b := range s.store.Blocked() {
		m[user] = b.By
	}
	return m
}

// disableBlocked disables the users that a cluster manager blocked on another
// control node. This control node checks the manager's right again.
func (s *Server) disableBlocked(from string, blocked map[string]string) {
	for user, by := range blocked {
		if s.store.State().Users[user].Disabled {
			continue
		}
		err := s.store.Commit(by, store.Change{SetDisabled: &store.Disable{User: user, Disabled: true}}, func(st *store.State) error {
			if st.Users[by].Disabled || !st.Manages(by, store.RightClusterManager) {
				return errLostRight
			}
			if st.Manages(user, store.RightClusterManager) {
				return errors.New("a cluster manager can only be disabled on the main control node")
			}
			return nil
		})
		handle := s.store.State().Users[user].Handle
		if err != nil {
			s.log.Warn("did not disable a user who was blocked on another control node", "controlNode", from, "user", handle, "error", err)
			continue
		}
		s.audit(by, "disabled user", handle)
		if err := s.sessions.EndUser(user); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
	}
}

// copied follows a change that was made on the main control node, in the same
// way as the management page does there. The store calls it.
func (s *Server) copied(c store.Change) {
	user := ""
	switch {
	case c.SetDisabled != nil:
		user = c.SetDisabled.User
	case c.Reinvite != nil:
		user = c.Reinvite.User
	case c.SetAccess != nil && c.SetAccess.RequireAuthenticator != nil && *c.SetAccess.RequireAuthenticator:
		// Users without an authenticator app cannot use a sign-in anyway, and the
		// next check finds that out. Only their old ones must not come back.
		if s.lacksAuthenticator(c.SetAccess.User) {
			user = c.SetAccess.User
		}
	}
	if user != "" {
		if err := s.sessions.EndUser(user); err != nil {
			s.log.Error("could not delete a sign-in", "error", err)
		}
	}
}

func (s *Server) lacksAuthenticator(user string) bool {
	u, ok := s.store.State().Users[user]
	return ok && len(u.TOTPSecret) == 0
}

// announceTakeover tells control nodes that are not connected that this is the
// main one now. They check the recovery key's signature.
func (s *Server) announceTakeover(ctx context.Context) {
	st := s.store.State()
	if st.TakenOver == nil {
		return
	}
	body, err := json.Marshal(link.Takeover{Name: st.TakenOver.Name, Term: st.TakenOver.Term, Signature: st.TakenOver.Signature})
	if err != nil {
		return
	}
	for _, n := range s.otherMembers() {
		s.cluster.mu.Lock()
		connected := s.cluster.links[n.Name] != nil
		s.cluster.mu.Unlock()
		if connected {
			continue
		}
		client, err := s.clientTo(n)
		if err != nil {
			continue
		}
		pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		req, err := http.NewRequestWithContext(pctx, http.MethodPost, "https://"+n.Address+link.TakeoverPath, bytes.NewReader(body))
		if err == nil {
			var res *http.Response
			if res, err = client.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}
		cancel()
		client.CloseIdleConnections()
		s.log.Info("told a control node that this is the main one", "controlNode", n.Name, "error", err)
	}
}

// heardTakeover makes this control node follow a new main one.
func (s *Server) heardTakeover(w http.ResponseWriter, r *http.Request) {
	var t link.Takeover
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&t); err != nil {
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	st := s.store.State()
	if st.Cluster == nil || t.Name == s.cfg.Name || st.CheckTakeover(store.Takeover{Name: t.Name, Term: t.Term, Signature: t.Signature}) != nil {
		http.Error(w, "not accepted", http.StatusForbidden)
		return
	}
	s.cluster.mu.Lock()
	news := s.cluster.newMain == nil || s.cluster.newMain.Term < t.Term
	if news {
		s.cluster.newMain = &t
	}
	s.cluster.mu.Unlock()
	if news {
		s.log.Warn("another control node has taken over as the main one", "controlNode", t.Name)
		s.audit("control:"+t.Name, "became the main control node", "")
		s.store.Outdated()
		s.roleChanged()
	}
	writeJSON(w, struct{}{})
}

// roleChanged ends the links that do not fit who the main control node is now.
func (s *Server) roleChanged() {
	isMain, main := s.store.IsMain(), s.mainName()
	for _, l := range s.cluster.list() {
		if isMain == l.toMain || !isMain && l.name != main {
			l.cancel(errors.New("the main control node has changed"))
		}
	}
	s.cluster.mu.Lock()
	role := fmt.Sprint(isMain, main)
	changed := s.cluster.role != role
	s.cluster.role = role
	s.cluster.mu.Unlock()
	if changed {
		poke(s.cluster.changed)
		s.nudgeBrowsers()
	}
}

// refreshNow makes open connections follow the configuration.
func (s *Server) refreshNow() { poke(s.refresh) }
