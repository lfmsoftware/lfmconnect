// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

const testPassword = "correct horse battery"

func addDispatcher(t *testing.T, s *Server, handle string) {
	t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	u := store.User{
		ID: handle, Name: handle, Email: handle + "@example.com", Phone: "1", Handle: handle,
		RHA68Handle: "R-" + handle, PasswordHash: hash, Networks: []string{store.NetworkRHA68},
		Grants: []store.Grant{
			{Scope: store.ScopeCluster, Right: store.RightListen},
			{Scope: store.ScopeCluster, Right: store.RightTalk},
		},
	}
	if err := s.store.Commit("test", store.Change{AddUser: &u}, nil); err != nil {
		t.Fatal(err)
	}
}

func testSession(t *testing.T, s *Server, user string) string {
	t.Helper()
	token, _, err := s.sessions.Create(auth.Session{User: user, Device: "test"})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// testClient is a complete client that follows docs/client-interface.md.
type testClient struct {
	t    *testing.T
	conn *websocket.Conn
	mic  *webrtc.TrackLocalStaticSample

	mu      sync.Mutex
	state   viewState
	denied  string
	tick    uint64
	silent  bool // stops answering ticks
	heard   map[string]int
	audioUp bool
	pass    string
}

func dialDispatcher(t *testing.T, s *Server, handle string) *testClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // the test server's own certificate
	}}
	base := "https://" + s.cfg.WebAddr
	login, _ := json.Marshal(map[string]string{"name": handle, "password": testPassword, "code": ""})
	eventually(t, handle+" signs in", func() bool {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/api/login", bytes.NewReader(login))
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			return false // the server is still starting
		}
		defer func() { _ = res.Body.Close() }()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("sign-in: %d %s", res.StatusCode, b)
		}
		return true
	})
	return dialWith(t, base+"/ws", handle, &websocket.DialOptions{HTTPClient: client})
}

// dialWith connects somebody who has signed in.
func dialWith(t *testing.T, address, handle string, options *websocket.DialOptions) *testClient {
	t.Helper()
	conn, res, err := websocket.Dial(t.Context(), address, options)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		_ = res.Body.Close()
	}
	conn.SetReadLimit(maxBrowserMsg)
	c := &testClient{t: t, conn: conn, heard: map[string]int{}}
	c.mic, err = webrtc.NewTrackLocalStaticSample(opusCodec, "mic", "mic")
	if err != nil {
		t.Fatal(err)
	}
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			if _, _, err := tr.ReadRTP(); err != nil {
				return
			}
			c.mu.Lock()
			c.heard[tr.StreamID()]++
			c.mu.Unlock()
		}
	})
	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.audioUp = st == webrtc.PeerConnectionStateConnected
	})
	done := make(chan struct{})
	go func() { defer close(done); c.read(pc) }()
	t.Cleanup(func() { _ = conn.CloseNow(); _ = pc.Close(); <-done })
	eventually(t, handle+" has audio", func() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.audioUp && c.tick > 0 })
	return c
}

func (c *testClient) read(pc *webrtc.PeerConnection) {
	for {
		_, b, err := c.conn.Read(context.Background())
		if err != nil {
			return
		}
		var m toBrowser
		if err := json.Unmarshal(b, &m); err != nil {
			c.t.Error(err)
			return
		}
		c.mu.Lock()
		switch {
		case m.State != nil:
			c.state = *m.State
		case m.Pass != "":
			c.pass = m.Pass
		case m.Denied != nil:
			c.denied = m.Denied.Reason
		case m.Tick != 0:
			c.tick = m.Tick
		}
		silent := c.silent
		c.mu.Unlock()
		if m.Tick != 0 && !silent {
			c.send(map[string]any{"beat": m.Tick})
		}
		if m.Offer != "" {
			if err := c.answer(pc, m.Offer); err != nil {
				c.t.Error(err)
				return
			}
		}
	}
}

func (c *testClient) answer(pc *webrtc.PeerConnection, sdp string) error {
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}); err != nil {
		return err
	}
	// Pion puts the microphone in the section that the control node receives.
	if _, err := pc.AddTrack(c.mic); err != nil {
		return err
	}
	desc, err := pc.CreateAnswer(nil)
	if err != nil {
		return err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(desc); err != nil {
		return err
	}
	<-gathered
	c.send(map[string]any{"answer": pc.LocalDescription().SDP})
	return nil
}

func (c *testClient) send(m any) {
	b, err := json.Marshal(m)
	if err != nil {
		c.t.Error(err)
		return
	}
	_ = c.conn.Write(context.Background(), websocket.MessageText, b) // fails when the test is ending
}

func (c *testClient) ptt(on bool) {
	c.mu.Lock()
	tick := c.tick
	c.mu.Unlock()
	c.send(map[string]any{"ptt": map[string]any{"talkgroup": "tg", "on": on, "tick": tick}})
}

func (c *testClient) talkgroup() viewTalkgroup {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.state.Talkgroups) == 0 {
		return viewTalkgroup{}
	}
	return c.state.Talkgroups[0]
}

func (c *testClient) heardPackets() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.heard["tg"]
}

// speak sends microphone packets for the given time.
func (c *testClient) speak(d time.Duration) {
	c.t.Helper()
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if err := c.mic.WriteSample(media.Sample{Data: []byte{0xf8, 0xff, 0xfe}, Duration: 20 * time.Millisecond}); err != nil {
			c.t.Fatal(err)
		}
	}
}

// This is the first real test setup: one control node, two dispatchers and no
// radio node.
func TestTwoDispatchersTalkWithoutARadio(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")

	for _, turn := range []struct {
		from, to *testClient
		name     string
	}{{anna, bo, "anna (R-anna)"}, {bo, anna, "bo (R-bo)"}} {
		before, own := turn.to.heardPackets(), turn.from.heardPackets()
		turn.from.ptt(true)
		eventually(t, turn.name+" may talk", func() bool { return turn.from.talkgroup().Mine })
		eventually(t, "the other dispatcher sees "+turn.name, func() bool {
			tg := turn.to.talkgroup()
			return tg.Talker == turn.name && !tg.Mine
		})
		turn.from.speak(500 * time.Millisecond)
		if got := turn.to.heardPackets() - before; got < 15 {
			t.Errorf("the other dispatcher heard %d packets from %s, want about 25", got, turn.name)
		}
		if turn.from.heardPackets() != own {
			t.Errorf("%s heard their own voice", turn.name)
		}
		turn.from.ptt(false)
		eventually(t, "the talkgroup is idle", func() bool { return turn.to.talkgroup().Talker == "" })
	}
}

func TestSecondDispatcherIsToldBusy(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.ptt(true)
	eventually(t, "anna may talk", func() bool { return anna.talkgroup().Mine })
	bo.ptt(true)
	eventually(t, "bo is refused", func() bool {
		bo.mu.Lock()
		defer bo.mu.Unlock()
		return strings.Contains(bo.denied, "someone else is talking")
	})
	if !anna.talkgroup().Mine {
		t.Error("anna lost the turn")
	}
}

func TestTurnEndsWhenAClientStopsAnswering(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.ptt(true)
	eventually(t, "bo sees anna", func() bool { return bo.talkgroup().Talker != "" })
	anna.mu.Lock()
	anna.silent = true
	anna.mu.Unlock()
	start := time.Now()
	eventually(t, "the turn ends", func() bool { return bo.talkgroup().Talker == "" })
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Errorf("the turn ended after %v", d)
	}
}

func TestDispatchersSeeEachOther(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.send(map[string]any{"place": "  Station 2,\n desk 1 " + strings.Repeat("x", 100)})
	want := "Station 2, desk 1 " + strings.Repeat("x", maxText-18)

	eventually(t, "bo sees both terminals", func() bool {
		l := bo.talkgroup().Terminals
		return len(l) == 2 && l[0].Name == "anna (R-anna)" && l[0].Place == want && !l[0].Self && l[0].CanTalk &&
			l[1].Name == "bo (R-bo)" && l[1].Place == "" && l[1].Self
	})
	anna.ptt(true)
	eventually(t, "anna's terminal is marked as talking", func() bool {
		l := bo.talkgroup().Terminals
		return len(l) == 2 && l[0].Talking && !l[1].Talking
	})
	_ = anna.conn.CloseNow()
	eventually(t, "anna's terminal goes away", func() bool { return len(bo.talkgroup().Terminals) == 1 })
}

func TestNewInvitationEndsTheOldPassword(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	dialDispatcher(t, s, "anna")
	bo := dialDispatcher(t, s, "bo")
	token := testSession(t, s, "anna")

	w := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"user":"anna"}`))
	if err := s.store.Commit("test", store.Change{AddUser: &store.User{
		ID: "chief", Name: "Chief", Email: "chief@example.com", Phone: "1", Handle: "chief", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}}, nil); err != nil {
		t.Fatal(err)
	}
	s.reinviteUser(w, r, s.store.State().Users["chief"])
	var res struct{ Invite string }
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.Invite == "" {
		t.Fatalf("no invitation: %s", w.Body)
	}
	if auth.CheckPassword(testPassword, s.store.State().Users["anna"].PasswordHash) {
		t.Error("the old password still works")
	}
	if _, ok := s.sessions.Get(token); ok {
		t.Error("the old session still works")
	}
	eventually(t, "anna is disconnected", func() bool { return len(bo.talkgroup().Terminals) == 1 })

	body, _ := json.Marshal(map[string]string{"token": res.Invite, "password": "another horse 2"})
	w = httptest.NewRecorder()
	s.acceptInvite(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body)))
	if w.Code != http.StatusOK || !auth.CheckPassword("another horse 2", s.store.State().Users["anna"].PasswordHash) {
		t.Errorf("the new invitation does not work: %d %s", w.Code, w.Body)
	}
}

// A lost phone must not be able to listen or talk any more.
func TestEndingASignInDropsTheConnection(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.ptt(true)
	eventually(t, "bo sees anna talking", func() bool { return bo.talkgroup().Talker != "" })

	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
	id := ""
	for _, x := range s.signIns(r) {
		if x.Handle == "anna" && x.Online {
			id = x.ID
		}
	}
	w := httptest.NewRecorder()
	r = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"id":"`+id+`"}`))
	start := time.Now()
	s.endSignIn(w, r, s.store.State().Users["boss"])
	if w.Code != http.StatusOK {
		t.Fatalf("ending the sign-in: %d %s", w.Code, w.Body)
	}
	eventually(t, "anna is gone and no longer talks", func() bool {
		tg := bo.talkgroup()
		return tg.Talker == "" && len(tg.Terminals) == 1
	})
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("it took %v", d)
	}
	if s.sessions.Active(id) || len(s.signIns(r)) != 1 {
		t.Error("the sign-in still exists")
	}
}

func TestPhonesStaySignedInForLonger(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	secret := auth.RandomToken(20)
	if err := s.store.Commit("test", store.Change{AddUser: &store.User{
		ID: "chief", Name: "Chief", Email: "chief@example.com", Phone: "1", Handle: "chief", TOTPSecret: secret, PasswordHash: hash,
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager}},
	}}, nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, code string
		phone      bool
		want       time.Duration
	}{
		{"anna", "", false, auth.SessionLife},
		{"anna", "", true, auth.PhoneSessionLife},
		{"chief", auth.TOTPCode(secret, time.Now()), true, auth.SessionLife},
	} {
		body, _ := json.Marshal(map[string]any{
			"name": c.name, "password": testPassword, "code": c.code, "device": "Phone", "phone": c.phone,
		})
		w := httptest.NewRecorder()
		s.login(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body)))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body)
		}
		var res struct{ Expires time.Time }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if d := time.Until(res.Expires); d > c.want || d < c.want-time.Minute {
			t.Errorf("%s, phone %v: signed in for %v, want %v", c.name, c.phone, d, c.want)
		}
	}
}

func TestNewTalkgroupDoesNotCutATurn(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	addDispatcher(t, s, "bo")
	anna, bo := dialDispatcher(t, s, "anna"), dialDispatcher(t, s, "bo")
	anna.ptt(true)
	eventually(t, "anna may talk", func() bool { return anna.talkgroup().Mine })
	err := s.store.Commit("test", store.Change{AddTalkgroup: &store.Talkgroup{ID: "new", Name: "New", Network: store.NetworkRHA68}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	connected := func() int {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.browsers)
	}
	time.Sleep(500 * time.Millisecond)
	if !anna.talkgroup().Mine || bo.talkgroup().Talker == "" || connected() != 2 {
		t.Error("the turn was cut")
	}
	anna.ptt(false)
	eventually(t, "both get to connect again", func() bool { return connected() == 0 })
}

func TestDisablingAUserEndsTheirSignIns(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	if err := s.store.Commit("test", store.Change{AddUser: &store.User{
		ID: "chief", Name: "Chief", Email: "chief@example.com", Phone: "1", Handle: "chief", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}}, nil); err != nil {
		t.Fatal(err)
	}
	token := testSession(t, s, "anna")
	for _, disabled := range []string{"true", "false"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"user":"anna","disabled":`+disabled+`}`))
		s.disableUser(w, r, s.store.State().Users["chief"])
		if w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	if _, ok := s.sessions.Get(token); ok {
		t.Error("the old sign-in works again after the user was enabled")
	}
}
