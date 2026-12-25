// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package phone

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/ice/v4"
	"github.com/pion/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

const (
	maxMessage = 1 << 20
	deadAfter  = 5 * time.Second
	// tickLost is the silence after which the connection counts as bad.
	tickLost = 1500 * time.Millisecond
	// holdLost ends talking when the app stops confirming the button.
	holdLost = time.Second
	// tail keeps the microphone on after a release, for the last syllable.
	tail = 120 * time.Millisecond
	// answerTime is how long a request to talk may stay unanswered.
	answerTime   = 2 * time.Second
	voiceBitrate = 32000
)

var errSignedOut = errors.New("signed out")

// message is what the client sends. Exactly one field is set.
type message struct {
	Answer  string          `json:"answer,omitempty"`
	Beat    uint64          `json:"beat,omitempty"`
	PTT     *pttRequest     `json:"ptt,omitempty"`
	Channel *channelRequest `json:"channel,omitempty"`
	Place   *string         `json:"place,omitempty"`

	Language string `json:"language,omitempty"`
}

type pttRequest struct {
	Talkgroup string `json:"talkgroup"`
	On        bool   `json:"on"`
	Tick      uint64 `json:"tick"`
}

type channelRequest struct {
	Radio   string `json:"radio"`
	Channel int    `json:"channel"`
}

type received struct {
	Tick   uint64          `json:"tick"`
	Offer  string          `json:"offer"`
	Pass   string          `json:"pass"`
	State  json.RawMessage `json:"state"`
	Denied *struct {
		Talkgroup string `json:"talkgroup"`
		Reason    string `json:"reason"`
	} `json:"denied"`
}

type talkPhase int

const (
	idle    talkPhase = iota
	asking            // pressed, waiting for the control node
	talking           // the control node lets us talk
	ending            // released, sending the last syllable
	spent             // refused or cut; the button must be released first
)

// session is one live connection.
type session struct {
	c      *Client
	cancel context.CancelCauseFunc
	out    chan message
	mic    *webrtc.TrackLocalStaticSample
	pc     *webrtc.PeerConnection

	mu        sync.Mutex
	link      int
	tick      uint64
	tickAt    time.Time
	phase     talkPhase
	talkgroup string
	since     time.Time // when the phase began
	pressedAt time.Time
	heldAt    time.Time
	enc       *opus.Encoder
}

func (c *Client) connect(ctx context.Context) error {
	base, path, limit := c.at(), "/ws", requestTime
	c.mu.Lock()
	if len(c.signIn.Nodes) > 1 {
		limit = dialTime
	}
	c.mu.Unlock()
	if base != c.base {
		var err error
		if path, err = c.ticket(); err != nil {
			return err
		}
	}
	dialCtx, cancelDial := context.WithTimeout(ctx, limit)
	defer cancelDial()
	conn, res, err := websocket.Dial(dialCtx, base+path, &websocket.DialOptions{HTTPClient: c.http, HTTPHeader: c.header(base)})
	if res != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		if res != nil && res.StatusCode == http.StatusUnauthorized && base == c.base {
			return errSignedOut
		}
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxMessage)

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	s := &session{c: c, cancel: cancel, out: make(chan message, 64), link: LinkConnecting}
	if err := s.prepareAudio(); err != nil {
		return err
	}
	defer func() { _ = s.pc.Close() }()

	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel(nil)
	wg.Go(func() { cancel(s.write(ctx, conn)) })
	wg.Go(func() { s.watch(ctx) })

	c.mu.Lock()
	c.live = s
	place := c.place
	c.mu.Unlock()
	s.send(message{Place: &place}) // the control node forgets it between connections
	defer func() {
		c.mu.Lock()
		c.live = nil
		c.mu.Unlock()
		// Closing the connection ends the turn on the control node.
		s.mu.Lock()
		held := s.phase == asking || s.phase == talking
		s.phase = idle
		s.mu.Unlock()
		c.mix.mute(false)
		if held {
			c.listener.TalkCut()
		}
	}()
	err = s.read(ctx, conn)
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return err
}

func (s *session) prepareAudio() error {
	codec := webrtc.RTPCodecCapability{
		MimeType: webrtc.MimeTypeOpus, ClockRate: sampleRate, Channels: 2,
		SDPFmtpLine: "minptime=20;useinbandfec=1",
	}
	me := &webrtc.MediaEngine{}
	err := me.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: codec, PayloadType: 111}, webrtc.RTPCodecTypeAudio)
	if err != nil {
		return err
	}
	var se webrtc.SettingEngine
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	s.pc, err = webrtc.NewAPI(webrtc.WithMediaEngine(me), webrtc.WithSettingEngine(se)).NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return err
	}
	if s.mic, err = webrtc.NewTrackLocalStaticSample(codec, "mic", "mic"); err != nil {
		_ = s.pc.Close()
		return err
	}
	s.pc.OnTrack(func(t *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		talkgroup := t.StreamID()
		for {
			p, _, err := t.ReadRTP()
			if err != nil {
				return
			}
			s.c.mix.push(talkgroup, p)
		}
	})
	s.pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		if st == webrtc.PeerConnectionStateFailed {
			s.cancel(errors.New("the audio connection failed"))
		}
	})
	return nil
}

func (s *session) answer(ctx context.Context, sdp string) error {
	if err := s.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}); err != nil {
		return err
	}
	// Pion puts the microphone in the section that the control node receives.
	sender, err := s.pc.AddTrack(s.mic)
	if err != nil {
		return err
	}
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(buf); err != nil {
				return
			}
		}
	}()
	desc, err := s.pc.CreateAnswer(nil)
	if err != nil {
		return err
	}
	gathered := webrtc.GatheringCompletePromise(s.pc)
	if err := s.pc.SetLocalDescription(desc); err != nil {
		return err
	}
	select {
	case <-gathered:
	case <-ctx.Done():
		return ctx.Err()
	}
	s.send(message{Answer: s.pc.LocalDescription().SDP})
	return nil
}

func (s *session) write(ctx context.Context, conn *websocket.Conn) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m := <-s.out:
			b, err := json.Marshal(m)
			if err != nil {
				return err
			}
			wctx, cancel := context.WithTimeout(ctx, deadAfter)
			err = conn.Write(wctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				return err
			}
		}
	}
}

// send never blocks. A full queue means that the connection is stuck, and a lost
// release would be dangerous, so the connection is closed instead.
func (s *session) send(m message) {
	select {
	case s.out <- m:
	default:
		s.cancel(errors.New("the connection is stuck"))
	}
}

func (s *session) read(ctx context.Context, conn *websocket.Conn) error {
	for {
		rctx, cancel := context.WithTimeout(ctx, deadAfter)
		_, b, err := conn.Read(rctx)
		cancel()
		if err != nil {
			return err
		}
		var m received
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("unreadable message: %w", err)
		}
		switch {
		case m.Tick != 0:
			s.send(message{Beat: m.Tick})
			s.ticked(m.Tick)
		case m.State != nil:
			if err := s.stateChanged(m.State); err != nil {
				return err
			}
		case m.Pass != "":
			s.c.heardPass(m.Pass)
		case m.Offer != "":
			// In the background, so that ticks are answered meanwhile.
			go func() {
				if err := s.answer(ctx, m.Offer); err != nil {
					s.cancel(fmt.Errorf("audio: %w", err))
				}
			}()
		case m.Denied != nil && m.Denied.Talkgroup != "":
			s.fail(m.Denied.Reason)
		case m.Denied != nil:
			s.c.listener.Refused(s.c.text(m.Denied.Reason))
		}
	}
}

func (s *session) ticked(tick uint64) {
	s.mu.Lock()
	s.tick, s.tickAt = tick, time.Now()
	changed := s.link != LinkConnected
	s.link = LinkConnected
	s.mu.Unlock()
	if changed {
		s.c.reached()
		s.c.listener.LinkChanged(LinkConnected)
	}
}

// watch ends talking when the control node or the app's button goes silent.
func (s *session) watch(ctx context.Context) {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.mu.Lock()
		now := time.Now()
		lost := s.link == LinkConnected && now.Sub(s.tickAt) > tickLost
		if lost {
			s.link = LinkProblem
		}
		held := s.phase == asking || s.phase == talking
		abandoned := held && now.Sub(s.heldAt) > holdLost
		unanswered := s.phase == asking && now.Sub(s.since) > answerTime
		s.mu.Unlock()
		switch {
		case lost:
			s.c.listener.LinkChanged(LinkProblem)
			s.fail("the connection has a problem")
		case abandoned:
			s.fail("the phone is too slow to talk")
		case unanswered:
			s.fail("the control node did not answer")
		}
	}
}

// ---- Talking ----

func (s *session) enter(p talkPhase) {
	s.phase, s.since = p, time.Now()
	s.c.mix.mute(p == asking || p == talking || p == ending)
}

func (s *session) press(talkgroup string) {
	s.mu.Lock()
	if s.phase == asking || s.phase == talking {
		s.mu.Unlock()
		return
	}
	if s.link != LinkConnected {
		s.enter(spent)
		s.mu.Unlock()
		s.c.listener.TalkRefused(s.c.text("the connection has a problem"))
		return
	}
	defer s.mu.Unlock()
	if s.phase == ending {
		s.finish()
	}
	enc, err := opus.NewEncoder(opus.WithBitrate(voiceBitrate), opus.WithApplication(opus.ApplicationVoIP))
	if err != nil {
		panic(err) // the options are constant
	}
	s.enc, s.talkgroup = enc, talkgroup
	s.pressedAt, s.heldAt = time.Now(), time.Now()
	s.enter(asking)
	s.send(message{PTT: &pttRequest{talkgroup, true, s.tick}})
}

func (s *session) hold() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heldAt = time.Now()
}

func (s *session) release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.phase {
	case asking:
		s.finish()
	case talking:
		s.enter(ending)
		began := s.since
		time.AfterFunc(tail, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.phase == ending && s.since.Equal(began) {
				s.finish()
			}
		})
	case spent:
		s.enter(idle)
	case idle, ending:
	}
}

// finish tells the control node that the turn is over. The lock must be held.
func (s *session) finish() {
	s.send(message{PTT: &pttRequest{s.talkgroup, false, 0}})
	s.enter(idle)
}

// fail ends a turn that the control node refused, or that cannot go on.
func (s *session) fail(reason string) {
	s.mu.Lock()
	was := s.phase
	if was == asking || was == talking {
		s.finish()
		s.enter(spent)
	}
	s.mu.Unlock()
	switch was {
	case asking:
		s.c.listener.TalkRefused(s.c.text(reason))
	case talking:
		s.c.listener.TalkCut()
	case idle, ending, spent:
	}
}

func (s *session) stateChanged(raw json.RawMessage) error {
	var st struct {
		Talkgroups []struct {
			ID   string `json:"id"`
			Mine bool   `json:"mine"`
		} `json:"talkgroups"`
		ControlNodes []controlNode `json:"controlNodes"`
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return fmt.Errorf("unreadable state: %w", err)
	}
	s.c.heardNodes(st.ControlNodes)
	s.mu.Lock()
	mine := false
	for _, tg := range st.Talkgroups {
		mine = mine || tg.Mine && tg.ID == s.talkgroup
	}
	permitted := s.phase == asking && mine
	cut := false
	if permitted {
		s.enter(talking)
	} else if s.phase == talking && !mine {
		// Right after a quick second press, this may still be the end of the
		// turn before it. Then the answer to this press is yet to come.
		if time.Since(s.pressedAt) < time.Second {
			s.enter(asking)
		} else {
			s.finish()
			s.enter(spent)
			cut = true
		}
	}
	s.mu.Unlock()
	s.c.listener.StateChanged(string(raw))
	if permitted {
		s.c.listener.TalkPermitted()
	}
	if cut {
		s.c.listener.TalkCut()
	}
	return nil
}

func (s *session) writeMic(pcm []byte) bool {
	s.mu.Lock()
	phase, enc := s.phase, s.enc
	s.mu.Unlock()
	if phase == asking {
		return true
	}
	if phase != talking && phase != ending {
		return false
	}
	if len(pcm) != frameSamples*2 {
		return true
	}
	packet := make([]byte, 1500)
	n, err := enc.Encode(pcm, packet)
	if err != nil {
		return true
	}
	_ = s.mic.WriteSample(media.Sample{Data: packet[:n], Duration: frameTime}) // fails only when disconnected
	return true
}
