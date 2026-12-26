// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/coder/websocket"
	"github.com/pion/ice/v4"
	"github.com/pion/rtp"
	"github.com/pion/transport/v5/stdnet"
	"github.com/pion/webrtc/v4"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/core"
	"github.com/lfmsoftware/lfmconnect/internal/lang"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/store"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

const (
	opusClock        = 48000
	samplesPerPacket = opusClock / 50
	maxBrowserMsg    = 128 << 10
	maxText          = 40 // characters
)

// newMedia prepares browser audio. All browsers share one UDP port, so a
// firewall needs only one opening. onNodePacket gets the packets that come from
// radio nodes.
func newMedia(port int, publicIP string, onNodePacket func(*net.UDPConn, netip.AddrPort, []byte)) (*webrtc.API, error) {
	system, err := stdnet.NewNet()
	if err != nil {
		return nil, err
	}
	mux, err := ice.NewMultiUDPMuxFromPort(port, ice.UDPMuxFromPortWithLoopback(),
		ice.UDPMuxFromPortWithNet(sharedNet{system, onNodePacket}))
	if err != nil {
		return nil, err
	}
	var se webrtc.SettingEngine
	se.SetICEUDPMux(mux)
	se.SetIncludeLoopbackCandidate(true)
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	if publicIP != "" {
		if err := se.SetICEAddressRewriteRules(webrtc.ICEAddressRewriteRule{
			External: []string{publicIP}, AsCandidateType: webrtc.ICECandidateTypeHost,
		}); err != nil {
			return nil, err
		}
	}
	me := &webrtc.MediaEngine{}
	err = me.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: opusCodec,
		PayloadType:        111,
	}, webrtc.RTPCodecTypeAudio)
	if err != nil {
		return nil, err
	}
	return webrtc.NewAPI(webrtc.WithSettingEngine(se), webrtc.WithMediaEngine(me)), nil
}

var opusCodec = webrtc.RTPCodecCapability{
	MimeType: webrtc.MimeTypeOpus, ClockRate: opusClock, Channels: 2,
	SDPFmtpLine: "minptime=20;useinbandfec=1",
}

// browser is one open web dispatcher.
type browser struct {
	s       *Server
	user    store.User
	id      string
	session string // the ID of the sign-in
	sess    auth.Session
	public  string // the terminal's ID that other users see
	conn    *websocket.Conn
	cancel  context.CancelCauseFunc
	pc      *webrtc.PeerConnection
	listen  []string
	talk    []string // the talkgroups the user may talk to
	tracks  map[string]*outTrack
	kick    chan struct{}

	mu     sync.Mutex
	place  string // typed by the user: a location or a role
	lang   lang.Language
	floors map[string]core.Floor
	muted  map[string]bool // radios that received for too long
	ranOut map[string]bool // talkgroups where the time limit ended the user's latest turn
	stale  bool            // connects again when nobody talks, to get new talkgroups
	tick   uint64
	sentAt map[uint64]time.Time
	// talking has the user's turn in each talkgroup that gets the user's voice.
	// The turns are separate: one can end while the others go on.
	talking map[string]uint64
}

// Messages from the browser. Exactly one field is set.
type fromBrowser struct {
	Answer  string          `json:"answer"`
	Beat    uint64          `json:"beat"`
	PTT     *pttRequest     `json:"ptt"`
	Channel *channelRequest `json:"channel"`
	Place   *string         `json:"place"`
	// Language replaces the one from the connection's Accept-Language header.
	Language string `json:"language"`
	// SignOut ends the sign-in. It is for a page that came from another control
	// node, which cannot use the cookie here.
	SignOut bool `json:"signOut"`
}

// pttRequest names one talkgroup or several.
type pttRequest struct {
	Talkgroup  string   `json:"talkgroup"`
	Talkgroups []string `json:"talkgroups"`
	On         bool     `json:"on"`
	Tick       uint64   `json:"tick"`
}

func (p pttRequest) all() []string {
	list := slices.Clone(p.Talkgroups)
	if p.Talkgroup != "" {
		list = append(list, p.Talkgroup)
	}
	slices.Sort(list)
	return slices.Compact(list)
}

type channelRequest struct {
	Radio   string `json:"radio"`
	Channel int    `json:"channel"`
}

// Messages to the browser. Exactly one field is set.
type toBrowser struct {
	Tick  uint64     `json:"tick,omitempty"`
	Offer string     `json:"offer,omitempty"`
	State *viewState `json:"state,omitempty"`
	// Pass continues the sign-in on another control node, see pass.go.
	Pass   string      `json:"pass,omitempty"`
	Denied *deniedInfo `json:"denied,omitempty"`
}

type deniedInfo struct {
	Talkgroup string `json:"talkgroup,omitempty"`
	Reason    string `json:"reason"`
}

type viewState struct {
	Cluster    string          `json:"cluster"`
	Node       string          `json:"node"`    // the control node's name
	Version    string          `json:"version"` // the control node's software
	Handle     string          `json:"handle"`
	Manager    bool            `json:"manager"`
	Talkgroups []viewTalkgroup `json:"talkgroups"`
	// NoAuthenticator is set while the user signs in with a password only, so
	// that the page can recommend an authenticator app.
	NoAuthenticator bool `json:"noAuthenticator,omitempty"`
	// Token is a warning about the token for downloading updates. Cluster
	// managers get it first, and the others when it is urgent.
	Token *tokenProblem `json:"downloadToken,omitempty"`
	// ControlNodes lists the cluster's control nodes, if there are several.
	ControlNodes []viewControlNode `json:"controlNodes,omitempty"`
}

type viewTalkgroup struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Network string `json:"network"`
	CanTalk bool   `json:"canTalk"`
	Talker  string `json:"talker,omitempty"`
	Mine    bool   `json:"mine,omitempty"`
	ByRadio bool   `json:"byRadio,omitempty"`
	// TalkLimit is how long a call may last, in seconds. While Mine is set, it
	// is the limit of the user's turn, which later changes do not touch.
	TalkLimit int `json:"talkLimit"`
	// TalkLeft is how much of the user's turn is left, in milliseconds. It is
	// not a clock time, because the user's clock may be wrong.
	TalkLeft int64 `json:"talkLeftMs,omitempty"`
	// LimitReached is set when the talk time limit ended the user's latest
	// turn, until the user presses PTT again.
	LimitReached bool        `json:"limitReached,omitempty"`
	Radios       []viewRadio `json:"radios"`
	// Terminals are the dispatcher terminals connected now, this one included.
	Terminals []viewTerminal `json:"terminals"`
}

type viewTerminal struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Place   string `json:"place,omitempty"`
	CanTalk bool   `json:"canTalk"`
	Talking bool   `json:"talking,omitempty"`
	Self    bool   `json:"self,omitempty"`
}

type viewRadio struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Online bool   `json:"online"`
	// TimedOut is set while the radio is muted, because it received for longer
	// than the talk time limit. It ends when the radio's channel clears.
	TimedOut bool `json:"timedOut,omitempty"`
	link.Status
	Channels   int  `json:"channels"`
	CanChannel bool `json:"canChannel"`
	// Current is the channel in use, if it has been described. List holds the
	// described channels that can be chosen.
	Current *viewChannel  `json:"current,omitempty"`
	List    []viewChannel `json:"channelList,omitempty"`
}

type viewChannel struct {
	Number   int    `json:"number"`
	Name     string `json:"name"` // the official one
	Tactical string `json:"tacticalName,omitempty"`
	RX       int64  `json:"rx"`           // hertz
	TX       int64  `json:"tx,omitempty"` // missing on a channel that is only for listening
}

// allowed returns the talkgroups where a user has a right, in a stable order.
func allowed(st *store.State, user string, right store.Right) []string {
	var ids []string
	for id := range st.Talkgroups {
		if st.Can(user, right, id) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		x, y := st.Talkgroups[a], st.Talkgroups[b]
		return strings.Compare(x.Network+x.Name+x.ID, y.Network+y.Name+y.ID)
	})
	return ids
}

func (s *Server) serveBrowser(w http.ResponseWriter, r *http.Request) {
	user, sess, hosts, ok := s.connecting(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: hosts}) // refuses other origins
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxBrowserMsg)

	deadline, stop := context.WithDeadline(r.Context(), s.expires(user, sess))
	defer stop()
	ctx, cancel := context.WithCancelCause(deadline)
	defer cancel(nil)
	b := &browser{
		s: s, user: user, conn: conn, cancel: cancel,
		id:     fmt.Sprintf("user:%s:%x", user.ID, auth.RandomToken(8)),
		public: newID(), session: sess.ID, sess: sess,
		lang:    lang.Choose(r.Header.Get("Accept-Language")),
		listen:  allowed(s.store.State(), user.ID, store.RightListen),
		tracks:  map[string]*outTrack{},
		floors:  map[string]core.Floor{},
		muted:   map[string]bool{},
		ranOut:  map[string]bool{},
		sentAt:  map[uint64]time.Time{},
		talking: map[string]uint64{},
		kick:    make(chan struct{}, 1),
	}
	b.talk = allowed(s.store.State(), user.ID, store.RightTalk)
	log := s.log.With("user", user.Handle)
	offer, err := b.startMedia(ctx)
	if err != nil {
		log.Error("could not start browser audio", "error", err)
		return
	}
	defer func() { _ = b.pc.Close() }()

	s.mu.Lock()
	s.browsers[b] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.browsers, b)
		s.mu.Unlock()
		b.stopTalking("connection lost")
		for _, tg := range b.listen {
			s.hub.Leave(tg, b.id)
		}
		s.nudgeBrowsers()
	}()
	st := s.store.State()
	for _, tg := range b.listen {
		err := s.hub.Join(tg, core.Member{
			ID: b.id, Name: displayName(user, st.Talkgroups[tg].Network), Kind: core.KindUser,
			Networks: user.Networks, CanTalk: st.Can(user.ID, store.RightTalk, tg), Sink: b,
		})
		if err != nil {
			log.Error("could not join a talkgroup", "talkgroup", tg, "error", err)
		}
	}
	b.stateChanged(s.store.State()) // it may have changed since the start
	if !s.sessions.Active(sess.ID) {
		cancel(errSessionEnded)
	}
	s.nudgeBrowsers()

	go func() { cancel(b.write(ctx, offer)) }()
	err = b.read(ctx)
	if cause := context.Cause(ctx); cause != nil {
		err = cause
	}
	log.Info("browser disconnected", "why", err)
}

// displayName is what other dispatchers see. Contact details stay private.
func displayName(u store.User, network string) string {
	switch {
	case network == store.NetworkRHA68 && u.RHA68Handle != "":
		return u.Handle + " (" + u.RHA68Handle + ")"
	case network == store.NetworkHAM && u.Callsign != "":
		return u.Handle + " (" + u.Callsign + ")"
	}
	return u.Handle
}

func (b *browser) startMedia(ctx context.Context) (offer string, err error) {
	b.pc, err = b.s.media.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = b.pc.Close()
		}
	}()
	_, err = b.pc.AddTransceiverFromKind(webrtc.RTPCodecTypeAudio,
		webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionRecvonly})
	if err != nil {
		return "", err
	}
	for _, tg := range b.listen {
		// The browser finds the talkgroup from the stream ID.
		t, err := webrtc.NewTrackLocalStaticRTP(opusCodec, "audio", tg)
		if err != nil {
			return "", err
		}
		tr, err := b.pc.AddTransceiverFromTrack(t,
			webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly})
		if err != nil {
			return "", err
		}
		go discardRTCP(tr.Sender())
		b.tracks[tg] = &outTrack{name: b.s.talkgroupName(tg), track: t, start: time.Now()}
	}
	b.pc.OnTrack(func(t *webrtc.TrackRemote, _ *webrtc.RTPReceiver) { b.readMic(t) })
	desc, err := b.pc.CreateOffer(nil)
	if err != nil {
		return "", err
	}
	gathered := webrtc.GatheringCompletePromise(b.pc)
	if err := b.pc.SetLocalDescription(desc); err != nil {
		return "", err
	}
	select {
	case <-gathered:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return b.pc.LocalDescription().SDP, nil
}

func discardRTCP(s *webrtc.RTPSender) {
	buf := make([]byte, 1500)
	for {
		if _, _, err := s.Read(buf); err != nil {
			return
		}
	}
}

func (b *browser) readMic(t *webrtc.TrackRemote) {
	for {
		p, _, err := t.ReadRTP()
		if err != nil {
			return
		}
		if len(p.Payload) == 0 {
			continue
		}
		// Only this microphone goes to several talkgroups. What the user hears
		// from one of them never comes this way.
		for tg := range b.turns() {
			b.s.hub.Audio(tg, b.id, p.Payload)
		}
	}
}

// turns returns a copy of the user's turns.
func (b *browser) turns() map[string]uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return maps.Clone(b.talking)
}

// outTrack sends one talkgroup's audio to a browser.
type outTrack struct {
	name  string // the talkgroup's, for the log if it is deleted during a turn
	track *webrtc.TrackLocalStaticRTP
	start time.Time
	spurt uint64
	seq   uint16
	ts    uint32
}

// Audio implements core.Sink. The hub's lock protects the outTrack.
func (b *browser) Audio(talkgroup string, spurt uint64, opus []byte) {
	o := b.tracks[talkgroup]
	if o == nil {
		return
	}
	o.seq++
	o.ts += samplesPerPacket
	if len(opus) == 0 {
		return // lost on the way here; the browser sees the gap and covers it up
	}
	first := spurt != o.spurt
	if first {
		// The clock must keep running through silence. Otherwise the browser
		// takes the pause for network delay and holds the audio back.
		o.spurt = spurt
		now := uint32(time.Since(o.start).Milliseconds() * opusClock / 1000) //nolint:gosec // RTP time wraps around
		if int32(now-o.ts) > 0 {                                             //nolint:gosec // comparison of wrapping time
			o.ts = now
		}
	}
	_ = o.track.WriteRTP(&rtp.Packet{ // fails only when the browser is gone
		Header:  rtp.Header{Version: 2, Marker: first, SequenceNumber: o.seq, Timestamp: o.ts},
		Payload: opus,
	})
}

// FloorChanged implements core.Sink.
func (b *browser) FloorChanged(talkgroup string, f core.Floor) {
	b.mu.Lock()
	before := b.floors[talkgroup]
	b.floors[talkgroup] = f
	if spurt, ok := b.talking[talkgroup]; ok && f.Spurt != spurt {
		// Someone with priority took over, or the time ran out. The user must
		// press again to talk.
		b.ranOut[talkgroup] = before.Spurt == spurt && time.Since(before.Since) >= before.Limit
		b.s.audit(b.user.ID, "stopped talking", b.talkgroupName(talkgroup))
		delete(b.talking, talkgroup)
	}
	b.renewIfQuiet()
	b.mu.Unlock()
	b.nudge()
}

// RadioMuted implements core.Sink.
func (b *browser) RadioMuted(_, member string, muted bool) {
	b.mu.Lock()
	b.muted[member] = muted
	b.mu.Unlock()
	b.nudge()
}

func (b *browser) nudge() {
	select {
	case b.kick <- struct{}{}:
	default:
	}
}

// stateChanged closes the connection if the user's access has changed. The page
// then connects again and gets what the user may use now.
func (b *browser) stateChanged(st *store.State) {
	if u, ok := st.Users[b.user.ID]; !ok || u.Disabled {
		b.cancel(errors.New("the user is disabled"))
	} else if u.PasswordHash != b.user.PasswordHash {
		b.cancel(errors.New("the user's password was changed"))
	} else if len(u.InviteHash) > 0 {
		b.cancel(errors.New("the user's password was reset"))
	} else if u.LacksAuthenticator() {
		b.cancel(errors.New("the user must set up an authenticator app"))
	} else {
		listen, talk := allowed(st, u.ID, store.RightListen), allowed(st, u.ID, store.RightTalk)
		if lacks(listen, b.listen) || lacks(talk, b.talk) {
			b.cancel(errTalkgroups) // lost access ends at once
		}
		if !slices.Equal(b.listen, listen) || !slices.Equal(b.talk, talk) ||
			b.user.Callsign != u.Callsign || b.user.RHA68Handle != u.RHA68Handle {
			b.mu.Lock()
			b.stale = true
			b.renewIfQuiet()
			b.mu.Unlock()
		}
	}
	b.nudge()
}

// lacks reports whether any talkgroup of before is missing now.
func lacks(now, before []string) bool {
	return slices.ContainsFunc(before, func(tg string) bool { return !slices.Contains(now, tg) })
}

// renewIfQuiet closes a stale connection, but never in the middle of a turn.
// The caller holds b.mu.
func (b *browser) renewIfQuiet() {
	for _, f := range b.floors {
		if f.Spurt != 0 {
			return
		}
	}
	if b.stale {
		b.cancel(errTalkgroups)
	}
}

var errTalkgroups = errors.New("the user's talkgroups changed")

func (b *browser) send(ctx context.Context, m toBrowser) error {
	data, err := json.Marshal(m) //nolint:gosec // the pass is for this user
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	return b.conn.Write(ctx, websocket.MessageText, data)
}

func (b *browser) write(ctx context.Context, offer string) error {
	if err := b.send(ctx, toBrowser{State: b.view()}); err != nil {
		return err
	}
	if err := b.send(ctx, toBrowser{Offer: offer}); err != nil {
		return err
	}
	ticker := time.NewTicker(link.BeatInterval)
	defer ticker.Stop()
	var passed time.Time
	for {
		if time.Since(passed) > passEvery && len(b.s.store.State().Members()) > 1 {
			passed = time.Now()
			if err := b.send(ctx, toBrowser{Pass: b.s.newPass(b.sess)}); err != nil {
				return err
			}
		}
		var m toBrowser
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			m.Tick = b.nextTick()
		case <-b.kick:
			m.State = b.view()
		}
		if err := b.send(ctx, m); err != nil {
			return err
		}
	}
}

func (b *browser) nextTick() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tick++
	now := time.Now()
	b.sentAt[b.tick] = now
	for t, at := range b.sentAt {
		if now.Sub(at) > link.MaxAge {
			delete(b.sentAt, t)
		}
	}
	return b.tick
}

func (b *browser) isFresh(tick uint64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	at, ok := b.sentAt[tick]
	return ok && time.Since(at) <= link.MaxAge
}

func (b *browser) read(ctx context.Context) error {
	for {
		rctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		_, data, err := b.conn.Read(rctx)
		cancel()
		if err != nil {
			return err
		}
		var m fromBrowser
		if err := json.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("unreadable message: %w", err)
		}
		var denied []deniedInfo
		switch {
		case m.Answer != "":
			err := b.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: m.Answer})
			if err != nil {
				return fmt.Errorf("browser audio: %w", err)
			}
		case m.Beat != 0:
			if b.isFresh(m.Beat) {
				for tg, spurt := range b.turns() {
					b.s.hub.Beat(tg, b.id, spurt)
				}
			}
		case m.PTT != nil && !m.PTT.On:
			b.stopTalking("")
		case m.PTT != nil:
			denied = b.startTalking(*m.PTT)
		case m.Channel != nil:
			if err := b.changeChannel(ctx, *m.Channel); err != nil {
				denied = []deniedInfo{{Reason: err.Error()}}
			}
		case m.Place != nil:
			b.mu.Lock()
			b.place = cleanText(*m.Place)
			b.mu.Unlock()
			b.s.nudgeBrowsers()
		case m.SignOut:
			if _, err := b.s.endSession(b.session); err != nil {
				b.s.log.Error("could not delete a sign-in", "error", err)
			}
		case m.Language != "":
			b.mu.Lock()
			b.lang = lang.Choose(m.Language)
			b.mu.Unlock()
			b.nudge()
		}
		for _, d := range denied {
			d.Reason = b.language().Text(d.Reason)
			if err := b.send(ctx, toBrowser{Denied: &d}); err != nil {
				return err
			}
		}
	}
}

func (b *browser) language() lang.Language {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lang
}

// cleanText makes typed text safe to show on one line.
func cleanText(text string) string { return cleanLine(text, maxText) }

// cleanLine is cleanText with another limit, in characters.
func cleanLine(text string, limit int) string {
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsPrint(r)
	}), " ")
	if r := []rune(text); len(r) > limit {
		text = strings.TrimSpace(string(r[:limit]))
	}
	return text
}

// startTalking starts a turn in every talkgroup that the user asks for and that
// is free. It returns the ones that the user cannot talk in now.
func (b *browser) startTalking(p pttRequest) (denied []deniedInfo) {
	b.stopTalking("")
	b.mu.Lock()
	clear(b.ranOut)
	b.mu.Unlock()
	fresh := b.isFresh(p.Tick)
	limit := b.s.talkLimit(b.s.store.State(), p.all()...)
	for _, tg := range p.all() {
		err := errSlow
		if fresh {
			err = b.startTurn(tg, limit)
		}
		if err != nil {
			denied = append(denied, deniedInfo{Talkgroup: tg, Reason: err.Error()})
		}
	}
	return denied
}

var errSlow = errors.New("the connection is too slow to talk")

// talkLimit returns how long a call to the talkgroups may last. The smallest
// limit wins, also over talkgroups, so that the whole call ends at once.
func (s *Server) talkLimit(st *store.State, talkgroups ...string) time.Duration {
	limit := core.MaxTalk
	for _, tg := range talkgroups {
		limit = min(limit, time.Duration(st.TalkLimit(tg))*time.Second)
	}
	// The node would cut the call anyway, so the user is told beforehand.
	cut := func(maxTX int, talkgroup string) {
		if maxTX > 0 && slices.Contains(talkgroups, talkgroup) {
			limit = min(limit, time.Duration(maxTX)*time.Second)
		}
	}
	for _, r := range s.elsewhere().Radios {
		cut(r.MaxTX, st.Radios[r.ID].Talkgroup)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.radios {
		hello, _ := l.snapshot()
		cut(hello.MaxTX, l.radio.Talkgroup)
	}
	return limit
}

func (b *browser) startTurn(tg string, limit time.Duration) error {
	if !b.s.store.State().Can(b.user.ID, store.RightTalk, tg) {
		b.s.audit(b.user.ID, "refused to talk", tg)
		return core.ErrNotAllowed
	}
	spurt, err := b.s.hub.Talk(tg, b.id, limit)
	if err != nil {
		return err
	}
	b.mu.Lock()
	lost := b.floors[tg].Spurt != spurt
	if !lost {
		b.talking[tg] = spurt
	}
	b.mu.Unlock()
	if lost {
		return core.ErrBusy
	}
	b.s.audit(b.user.ID, "started talking", b.s.talkgroupName(tg))
	return nil
}

func (b *browser) stopTalking(why string) {
	b.mu.Lock()
	turns := b.talking
	b.talking = map[string]uint64{}
	b.mu.Unlock()
	for tg := range turns {
		b.s.hub.Release(tg, b.id)
		detail := b.talkgroupName(tg)
		if why != "" {
			detail += ": " + why
		}
		b.s.audit(b.user.ID, "stopped talking", detail)
	}
}

func (b *browser) changeChannel(ctx context.Context, c channelRequest) error {
	st := b.s.store.State()
	if !st.CanRadio(b.user.ID, store.RightChannel, c.Radio) {
		return errors.New("no permission to change this radio's channel")
	}
	if err := b.s.setChannel(ctx, b.user.ID, c.Radio, c.Channel); err != nil {
		return err
	}
	b.s.audit(b.user.ID, "changed channel", fmt.Sprintf("%s to %d", st.Radios[c.Radio].Name, c.Channel))
	return nil
}

// talkgroupName also knows a talkgroup that was deleted after b connected.
func (b *browser) talkgroupName(id string) string {
	name := b.s.talkgroupName(id)
	if o := b.tracks[id]; name == "" && o != nil {
		name = o.name
	}
	return name
}

func (s *Server) talkgroupName(id string) string { return s.store.State().Talkgroups[id].Name }

// terminals lists the dispatcher terminals of a talkgroup as b's user sees them.
func (s *Server) terminals(b *browser, tg store.Talkgroup, f core.Floor) []viewTerminal {
	st := s.store.State()
	list := []viewTerminal{}
	s.mu.Lock()
	for x := range s.browsers {
		if !slices.Contains(x.listen, tg.ID) {
			continue
		}
		x.mu.Lock()
		place := x.place
		x.mu.Unlock()
		list = append(list, viewTerminal{
			ID: x.public, Name: displayName(x.user, tg.Network), Place: place,
			CanTalk: st.Can(x.user.ID, store.RightTalk, tg.ID),
			Talking: f.Spurt != 0 && f.Member == x.id, Self: x == b,
		})
	}
	s.mu.Unlock()
	_, talker := origin(f.Member)
	for _, x := range s.elsewhere().Terminals {
		u, ok := st.Users[x.User]
		if !ok || !st.Can(u.ID, store.RightListen, tg.ID) {
			continue
		}
		list = append(list, viewTerminal{
			ID: x.ID, Name: displayName(u, tg.Network), Place: cleanText(x.Place),
			CanTalk: st.Can(u.ID, store.RightTalk, tg.ID), Talking: f.Spurt != 0 && f.Member == x.Member,
		})
	}
	if tg.Parrot {
		list = append(list, viewTerminal{
			ID: parrotID, Name: b.language().Text(parrotName), CanTalk: true,
			Talking: f.Spurt != 0 && talker == parrotID,
		})
	}
	slices.SortFunc(list, func(x, y viewTerminal) int {
		return cmp.Or(strings.Compare(x.Name, y.Name), strings.Compare(x.ID, y.ID))
	})
	return list
}

// view builds what this user may see.
func (b *browser) view() *viewState {
	st := b.s.store.State()
	v := &viewState{
		Cluster: st.Cluster.Name, Node: b.s.cfg.Name, Version: version.Version, Handle: b.user.Handle,
		Manager: st.Manages(b.user.ID, store.RightClusterManager) ||
			st.Manages(b.user.ID, store.RightRadioNodeManager),
		Talkgroups:      []viewTalkgroup{},
		NoAuthenticator: len(st.Users[b.user.ID].TOTPSecret) == 0,
	}
	v.ControlNodes = b.s.controlNodes(st)
	v.Token = b.s.token.Load().forUser(st.Manages(b.user.ID, store.RightClusterManager))
	b.mu.Lock()
	floors := make(map[string]core.Floor, len(b.floors))
	for k, f := range b.floors {
		floors[k] = f
	}
	muted, ranOut := maps.Clone(b.muted), maps.Clone(b.ranOut)
	b.mu.Unlock()
	for _, id := range b.listen {
		tg, f := st.Talkgroups[id], floors[id]
		vt := viewTalkgroup{
			ID: id, Name: tg.Name, Network: tg.Network,
			CanTalk: st.Can(b.user.ID, store.RightTalk, id),
			Talker:  f.Name, Mine: f.Spurt != 0 && f.Member == b.id,
			ByRadio: f.Spurt != 0 && f.Kind == core.KindRadio,
			Radios:  []viewRadio{}, Terminals: b.s.terminals(b, tg, f),
		}
		if _, talker := origin(f.Member); talker == parrotID {
			vt.Talker = b.language().Text(parrotName)
		}
		limit := f.Limit
		if vt.Mine {
			vt.TalkLeft = max(1, (f.Limit - time.Since(f.Since)).Milliseconds())
		} else {
			limit = b.s.talkLimit(st, id)
			vt.LimitReached = ranOut[id]
		}
		vt.TalkLimit = int(limit / time.Second)
		for _, r := range st.Radios {
			if r.Talkgroup != id {
				continue
			}
			vr := viewRadio{ID: r.ID, Name: r.Name, TimedOut: muted[radioMember(r.ID)], CanChannel: st.CanRadio(b.user.ID, store.RightChannel, r.ID)}
			if now, ok := b.s.findRadio(r.ID); ok {
				vr.Online, vr.Status, vr.Channels = true, now.Status, now.Channels
				vr.TimedOut = vr.TimedOut || now.Muted
				inUse := channelInUse(r.Details, now.hello(), now.Status)
				for _, c := range r.Details.Channels {
					vc := viewChannel{Number: c.Number, Name: c.Name, Tactical: c.Tactical, RX: c.RX, TX: c.TX}
					if c.Number == inUse {
						vr.Current = &vc
					}
					if vr.Channels > 1 && c.Number <= vr.Channels {
						vr.List = append(vr.List, vc)
					}
				}
			}
			vt.Radios = append(vt.Radios, vr)
		}
		slices.SortFunc(vt.Radios, func(x, y viewRadio) int { return strings.Compare(x.Name+x.ID, y.Name+y.ID) })
		v.Talkgroups = append(v.Talkgroups, vt)
	}
	return v
}
