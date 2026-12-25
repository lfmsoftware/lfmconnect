// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/opus"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/lang"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// nodeLink is the connection that sets up one node's radios.
type nodeLink struct {
	keyHash []byte
	cancel  context.CancelCauseFunc
	changed chan struct{}
	ask     chan link.NodeSetup

	mu     sync.Mutex
	state  link.NodeState
	report chan string // a report that somebody waits for
}

func (l *nodeLink) nudge() {
	select {
	case l.changed <- struct{}{}:
	default:
	}
}

func (l *nodeLink) snapshot() link.NodeState {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state
}

// nodeSetup lists the radios that a node must run.
func nodeSetup(st *store.State, nodeID string) []link.RadioSetup {
	list := []link.RadioSetup{}
	for _, r := range st.Radios {
		if r.Node == nodeID && r.Interface != nil {
			list = append(list, link.RadioSetup{ID: r.ID, Settings: *r.Interface, TalkLimit: r.TalkLimit})
		}
	}
	slices.SortFunc(list, func(a, b link.RadioSetup) int { return strings.Compare(a.ID, b.ID) })
	return list
}

func (s *Server) serveNodeSetup(w http.ResponseWriter, r *http.Request) {
	nodeID, keyHash, ok := s.nodeCert(w, r)
	if !ok {
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxSetup)

	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	l := &nodeLink{keyHash: keyHash, cancel: cancel, changed: make(chan struct{}, 1), ask: make(chan link.NodeSetup, 4)}
	s.mu.Lock()
	if old := s.nodes[nodeID]; old != nil {
		old.cancel(errors.New("the radio node connected again"))
	}
	s.nodes[nodeID] = l
	s.mu.Unlock()
	// The configuration may have changed since the check above.
	if !acceptsKey(s.store.State(), nodeID, keyHash) {
		cancel(errors.New("this radio node has been replaced"))
	}

	log := s.log.With("node", s.store.State().Nodes[nodeID].Name)
	log.Info("radio node connected", "from", s.clientIP(r))
	go func() { cancel(s.writeSetup(ctx, conn, nodeID, l)) }()
	for {
		rctx, stop := context.WithTimeout(ctx, link.DeadAfter)
		_, b, err := conn.Read(rctx)
		stop()
		var st link.NodeState
		if err == nil {
			err = json.Unmarshal(b, &st)
		}
		if err != nil {
			if cause := context.Cause(ctx); cause != nil {
				err = cause
			}
			log.Warn("radio node disconnected", "why", err)
			break
		}
		s.logUpdate(log, l.snapshot().Update, st.Update)
		l.mu.Lock()
		if st.Report != "" && l.report != nil {
			l.report <- st.Report
			l.report = nil
		}
		st.Report = ""
		roams := st.Roams && !l.state.Roams
		l.state = st
		l.mu.Unlock()
		if roams {
			l.nudge() // now it can have the list of control nodes
		}
		s.nudgeOthers()
	}
	s.mu.Lock()
	if s.nodes[nodeID] == l {
		delete(s.nodes, nodeID)
	}
	s.mu.Unlock()
}

func (s *Server) writeSetup(ctx context.Context, conn *websocket.Conn, nodeID string, l *nodeLink) error {
	setup := func() link.NodeSetup {
		st := s.store.State()
		m := link.NodeSetup{Radios: nodeSetup(st, nodeID)}
		if l.snapshot().Roams {
			for _, n := range st.Members() {
				m.Controls = append(m.Controls, link.ControlAddress{Name: n.Name, Address: n.Address, CA: n.CA})
			}
		}
		return m
	}
	for m := setup(); ; {
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		err = conn.Write(wctx, websocket.MessageText, b)
		cancel()
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.changed:
			m = setup()
		case m = <-l.ask:
		}
	}
}

type adminNode struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Enrolled bool         `json:"enrolled"`
	Online   bool         `json:"online"`
	Version  string       `json:"version"`
	Computer string       `json:"computer"`
	Cards    []radio.Card `json:"cards"`
	Radios   []adminRadio `json:"radios"`
	// Control is the control node that the radio node is connected to, if that
	// is not this one. Tests, readings and reports work only there.
	Control string `json:"control,omitempty"`
	// Update is missing when there is nothing to tell.
	Update *link.UpdateStatus `json:"update,omitempty"`
}

type adminRadio struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Network   string          `json:"network"`
	Talkgroup string          `json:"talkgroup"`
	Online    bool            `json:"online"`
	Interface *radio.Settings `json:"interface"`
	TalkLimit int             `json:"talkLimit"` // seconds; 0 means none of its own
	Details   radio.Details   `json:"details"`
	// Selectable is how many channels can be chosen from here now. Channel is
	// the number of the channel in use, or 0 if it is not known.
	Selectable int `json:"selectable"`
	Channel    int `json:"channel"`
	// UDP is false while the radio's speech has to go over TCP.
	UDP bool `json:"udp"`
}

func (s *Server) adminNodes(st *store.State) []adminNode {
	nodes := []adminNode{}
	elsewhere := s.elsewhere().Nodes
	for _, n := range st.Nodes {
		an := adminNode{ID: n.ID, Name: n.Name, Enrolled: len(n.KeyHash) > 0, Cards: []radio.Card{}, Radios: []adminRadio{}}
		s.mu.Lock()
		l := s.nodes[n.ID]
		s.mu.Unlock()
		x, connected := link.NodeState{}, l != nil
		if connected {
			x = l.snapshot()
		} else if i := slices.IndexFunc(elsewhere, func(p link.NodePresence) bool { return p.ID == n.ID }); i >= 0 {
			x, an.Control, connected = elsewhere[i].State, elsewhere[i].Control, true
		}
		if connected {
			an.Online, an.Version, an.Computer = true, x.Version, x.Computer
			an.Cards = append(an.Cards, x.Cards...)
			if x.Update != nil && x.Update.State != link.UpdateIdle {
				an.Update = x.Update
			}
		}
		for _, r := range st.Radios {
			if r.Node != n.ID {
				continue
			}
			now, online := s.findRadio(r.ID)
			if now.local != nil && l == nil { // a node from before v0.3
				hello, _ := now.local.snapshot()
				an.Online, an.Version = true, hello.Version
			}
			ar := adminRadio{
				ID: r.ID, Name: r.Name, Network: r.Network, Talkgroup: st.Talkgroups[r.Talkgroup].Name,
				Online: online, Interface: r.Interface, TalkLimit: r.TalkLimit,
				Details: r.Details, Channel: r.Details.Current, UDP: now.UDP,
			}
			if online {
				ar.Channel = channelInUse(r.Details, now.hello(), now.Status)
				if now.Channels > 1 {
					ar.Selectable = now.Channels
				}
			}
			an.Radios = append(an.Radios, ar)
		}
		slices.SortFunc(an.Radios, func(a, b adminRadio) int { return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID)) })
		nodes = append(nodes, an)
	}
	slices.SortFunc(nodes, func(a, b adminNode) int { return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID)) })
	return nodes
}

func (s *Server) addNode(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	n := store.Node{ID: newID(), Name: strings.TrimSpace(req.Name)}
	if s.commit(w, u, store.RightRadioNodeManager, store.Change{AddNode: &n}, "added radio node", n.Name) {
		s.makeOffer(w, u, n)
	}
}

// offerEnrolment makes a new code for an existing node, which is also how a
// broken or stolen node is replaced: its certificate stops working at once.
func (s *Server) offerEnrolment(w http.ResponseWriter, r *http.Request, u store.User) {
	n, ok := s.namedNode(w, r)
	if ok {
		s.makeOffer(w, u, n)
	}
}

func (s *Server) removeNode(w http.ResponseWriter, r *http.Request, u store.User) {
	n, ok := s.namedNode(w, r)
	if ok && s.commit(w, u, store.RightRadioNodeManager, store.Change{RemoveNode: &store.Remove{ID: n.ID}}, "removed radio node", n.Name) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) namedNode(w http.ResponseWriter, r *http.Request) (store.Node, bool) {
	var req struct {
		Node string `json:"node"`
	}
	if !readJSON(w, r, &req) {
		return store.Node{}, false
	}
	n, ok := s.store.State().Nodes[req.Node]
	if !ok {
		fail(w, http.StatusNotFound, "No such radio node.")
	}
	return n, ok
}

func (s *Server) makeOffer(w http.ResponseWriter, u store.User, n store.Node) {
	token := auth.RandomToken(32)
	expires := time.Now().Add(enrolLife).UTC()
	offer := store.Offer{Node: n.ID, TokenHash: auth.Hash(token), Expires: expires}
	if !s.commit(w, u, store.RightRadioNodeManager, store.Change{OfferEnrolment: &offer}, "made enrolment code", n.Name) {
		return
	}
	code := link.Enrolment{
		Address: s.cfg.NodeHost, CAHash: s.id.caHash(), NodeID: n.ID, Token: token, Expires: expires.Unix(),
	}.String()
	writeJSON(w, map[string]any{"node": n.Name, "code": code, "qr": qrImage(code), "expires": expires})
}

func (s *Server) addRadio(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Node      string          `json:"node"`
		Name      string          `json:"name"`
		Talkgroup string          `json:"talkgroup"`
		Interface *radio.Settings `json:"interface"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Node == "" || req.Interface == nil {
		fail(w, http.StatusBadRequest, "Choose a radio node and an interface card.")
		return
	}
	rd := store.Radio{
		ID: newID(), Name: strings.TrimSpace(req.Name), Talkgroup: req.Talkgroup, Node: req.Node, Interface: req.Interface,
		Network: s.store.State().Talkgroups[req.Talkgroup].Network,
	}
	if s.commit(w, u, store.RightRadioNodeManager, store.Change{AddRadio: &rd}, "added radio", rd.Name) {
		writeJSON(w, map[string]string{"id": rd.ID})
	}
}

func (s *Server) setInterface(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Radio     string         `json:"radio"`
		Interface radio.Settings `json:"interface"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	rd := s.store.State().Radios[req.Radio]
	change := store.Change{SetInterface: &store.Interface{Radio: req.Radio, Settings: req.Interface}}
	if s.commit(w, u, store.RightRadioNodeManager, change, "changed radio interface", rd.Name) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) setRadioLimit(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Radio   string `json:"radio"`
		Seconds int    `json:"seconds"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	detail := fmt.Sprintf("%s: %d seconds", s.store.State().Radios[req.Radio].Name, req.Seconds)
	change := store.Change{SetRadioLimit: &store.TalkLimit{ID: req.Radio, Seconds: req.Seconds}}
	if s.commit(w, u, store.RightRadioNodeManager, change, "changed talk time limit", detail) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) setDetails(w http.ResponseWriter, r *http.Request, u store.User) {
	var req store.Details
	if !readJSON(w, r, &req) {
		return
	}
	req.Details.Model = strings.TrimSpace(req.Details.Model)
	for i := range req.Details.Channels {
		c := &req.Details.Channels[i]
		c.Name, c.Tactical = strings.TrimSpace(c.Name), strings.TrimSpace(c.Tactical)
	}
	slices.SortFunc(req.Details.Channels, func(a, b radio.Channel) int { return cmp.Compare(a.Number, b.Number) })
	name := s.store.State().Radios[req.Radio].Name
	if s.commit(w, u, store.RightRadioNodeManager, store.Change{SetDetails: &req}, "changed radio details", name) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) removeRadio(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Radio string `json:"radio"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	rd := s.store.State().Radios[req.Radio]
	if s.commit(w, u, store.RightRadioNodeManager, store.Change{RemoveRadio: &store.Remove{ID: req.Radio}}, "removed radio", rd.Name) {
		writeJSON(w, struct{}{})
	}
}

func (s *Server) liveNode(w http.ResponseWriter, r *http.Request) *nodeLink {
	s.mu.Lock()
	l := s.nodes[r.URL.Query().Get("node")]
	s.mu.Unlock()
	if l == nil {
		fail(w, http.StatusConflict, "The radio node is not connected to this control node.")
	}
	return l
}

// nodeLive returns a node's cards and readings. Asking makes the node send them
// more often for a while. They go only to the manager who asks, not to every
// dispatcher.
func (s *Server) nodeLive(w http.ResponseWriter, r *http.Request, _ store.User) {
	l := s.liveNode(w, r)
	if l == nil {
		return
	}
	select {
	case l.ask <- link.NodeSetup{Watch: true}:
	default:
	}
	now, language := l.snapshot(), answerLanguage(w)
	now.Cards, now.Radios = slices.Clone(now.Cards), slices.Clone(now.Radios)
	translateCards(now.Cards, language)
	for i := range now.Radios {
		now.Radios[i].Problem = language.Text(now.Radios[i].Problem)
	}
	writeJSON(w, now)
}

// translateCards changes the list, which must be the caller's own.
func translateCards(cards []radio.Card, l lang.Language) {
	for i := range cards {
		cards[i].Problem = l.Text(cards[i].Problem)
		if cards[i].ID == radio.CardSimulated { // the others have the makers' names
			cards[i].Name = l.Text(cards[i].Name)
		}
	}
}

func (s *Server) nodeReport(w http.ResponseWriter, r *http.Request, _ store.User) {
	l := s.liveNode(w, r)
	if l == nil {
		return
	}
	got := make(chan string, 1)
	l.mu.Lock()
	busy := l.report != nil
	if !busy {
		l.report = got
	}
	l.mu.Unlock()
	if busy {
		fail(w, http.StatusConflict, "Another report is being made. Try again in a moment.")
		return
	}
	select {
	case l.ask <- link.NodeSetup{Report: true}:
	default:
	}
	select {
	case text := <-got:
		writeJSON(w, map[string]string{"report": text})
	case <-time.After(link.DeadAfter):
		l.mu.Lock()
		l.report = nil
		l.mu.Unlock()
		fail(w, http.StatusGatewayTimeout, "The radio node did not answer.")
	case <-r.Context().Done():
	}
}

const (
	// testLength is how long a test transmission lasts.
	testLength = 5 * time.Second
	// testSpurts are far above the hub's numbers, which start from the clock.
	testSpurts = 1 << 63
	testTone   = 1000
	// testVolume is the tone's peak, half of full scale. The levels are set so
	// that this gives the wanted deviation.
	testVolume = 0.5
)

// testRadio transmits a tone on one radio. It uses the same beats as speech, so
// the node's safety rules apply, and anyone who talks ends it.
func (s *Server) testRadio(w http.ResponseWriter, r *http.Request, u store.User) {
	var req struct {
		Radio string `json:"radio"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	s.mu.Lock()
	l := s.radios[req.Radio]
	s.mu.Unlock()
	if l == nil {
		fail(w, http.StatusConflict, "The radio is not connected to this control node.")
		return
	}
	if l.listenOnly() {
		fail(w, http.StatusConflict, "The radio is on a channel that is only for listening.")
		return
	}
	l.mu.Lock()
	busy := l.floor != 0 || l.test != 0 || l.status.Receiving || !l.status.DeviceOK
	var spurt uint64
	if !busy {
		spurt = testSpurts + uint64(time.Now().UnixNano()) //nolint:gosec // positive until the year 2262
		l.test, l.spurt = spurt, spurt
	}
	l.mu.Unlock()
	if busy {
		fail(w, http.StatusConflict, "The radio is in use, or its interface card is missing. Try again later.")
		return
	}
	s.audit(u.ID, "test transmission", l.radio.Name)
	l.beatNow()
	go s.playTest(l, spurt)
	writeJSON(w, map[string]float64{"seconds": testLength.Seconds()})
}

func (s *Server) playTest(l *radioLink, spurt uint64) {
	defer func() {
		l.mu.Lock()
		if l.test == spurt {
			l.test, l.spurt = 0, l.floor
		}
		l.mu.Unlock()
		l.beatNow()
	}()
	enc, err := opus.NewEncoder(opus.WithBitrate(32000), opus.WithApplication(opus.ApplicationVoIP))
	if err != nil {
		s.log.Error("could not make a test tone", "error", err)
		return
	}
	pcm, packet := make([]float32, radio.FrameSamples), make([]byte, 1500)
	tick := time.NewTicker(radio.FrameDuration)
	defer tick.Stop()
	for f := range int(testLength / radio.FrameDuration) {
		l.mu.Lock()
		over := l.test != spurt
		l.mu.Unlock()
		if over {
			return
		}
		for i := range pcm {
			t := float64(f*radio.FrameSamples+i) / radio.SampleRate
			pcm[i] = float32(testVolume * math.Sin(2*math.Pi*testTone*t))
		}
		n, err := enc.EncodeFloat32(pcm, packet)
		if err != nil {
			s.log.Error("could not make a test tone", "error", fmt.Errorf("encoding: %w", err))
			return
		}
		l.Audio(l.radio.Talkgroup, spurt, packet[:n])
		<-tick.C
	}
}
