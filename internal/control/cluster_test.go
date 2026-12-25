// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// gate is a TCP connection between two control nodes that a test can break.
type gate struct {
	l      net.Listener
	target string

	mu     sync.Mutex
	conns  []net.Conn
	closed bool
	frozen bool
}

func newGate(t *testing.T, target string) *gate {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // closed by the cleanup
	if err != nil {
		t.Fatal(err)
	}
	g := &gate{l: l, target: target}
	t.Cleanup(func() { _ = l.Close(); g.set(true, false) })
	go func() {
		for {
			a, err := l.Accept()
			if err != nil {
				return
			}
			g.mu.Lock()
			closed := g.closed
			g.mu.Unlock()
			b, err := net.Dial("tcp", target) //nolint:noctx // closed with the gate
			if closed || err != nil {
				_ = a.Close()
				if b != nil {
					_ = b.Close()
				}
				continue
			}
			g.mu.Lock()
			g.conns = append(g.conns, a, b)
			g.mu.Unlock()
			go g.copy(a, b)
			go g.copy(b, a)
		}
	}()
	return g
}

func (g *gate) copy(to, from net.Conn) {
	defer func() { _ = to.Close(); _ = from.Close() }()
	buf := make([]byte, 32<<10)
	for {
		n, err := from.Read(buf)
		if err != nil {
			return
		}
		for {
			g.mu.Lock()
			frozen := g.frozen
			g.mu.Unlock()
			if !frozen {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if _, err := to.Write(buf[:n]); err != nil {
			return
		}
	}
}

// set closes the gate, or freezes it so that the connections stay open but
// nothing gets through.
func (g *gate) set(closed, frozen bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.closed, g.frozen = closed, frozen
	if closed {
		for _, c := range g.conns {
			_ = c.Close()
		}
		g.conns = nil
	}
}

// testPasskey is a security key made of software.
type testPasskey struct {
	id  []byte
	key *ecdsa.PrivateKey
}

func newTestPasskey(t *testing.T) *testPasskey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &testPasskey{id: auth.RandomToken(16), key: key}
}

func (p *testPasskey) public(t *testing.T) []byte {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(p.key.Public())
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func clientData(kind string, challenge []byte, origin string) []byte {
	b, _ := json.Marshal(map[string]any{ //nolint:errchkjson // strings only
		"type": kind, "challenge": base64.RawURLEncoding.EncodeToString(challenge), "origin": origin,
	})
	return b
}

// authData says that the user was there and gave a PIN or fingerprint.
func authData(domain string, credential []byte) []byte {
	h := sha256.Sum256([]byte(domain))
	flags := byte(0x05)
	if credential != nil {
		flags |= 0x40
	}
	b := append(h[:], flags, 0, 0, 0, 1)
	if credential != nil {
		b = append(b, make([]byte, 16)...)
		b = binary.BigEndian.AppendUint16(b, uint16(len(credential))) //nolint:gosec // short
		b = append(b, credential...)
	}
	return b
}

func (p *testPasskey) sign(t *testing.T, challenge []byte) auth.PasskeyAnswer {
	t.Helper()
	a := auth.PasskeyAnswer{
		ID: p.id, AuthData: authData("localhost", nil), ClientData: clientData("webauthn.get", challenge, "https://localhost"),
	}
	h := sha256.Sum256(a.ClientData)
	sum := sha256.Sum256(append(bytes.Clone(a.AuthData), h[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	a.Signature = sig
	return a
}

// webOK is webCall for a request that must succeed.
func webOK(t *testing.T, s *Server, path, cookie string, body map[string]any) map[string]any {
	t.Helper()
	code, answer, _ := webCall(t, s, path, cookie, body)
	if code != http.StatusOK {
		t.Fatalf("%s: %d %v", path, code, answer)
	}
	return answer
}

func unbase64(t *testing.T, v any) []byte {
	t.Helper()
	text, _ := v.(string)
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(b) == 0 {
		t.Fatalf("not base64: %v", v)
	}
	return b
}

// manager is a cluster manager with a passkey.
type manager struct {
	key    *testPasskey
	secret []byte
}

func addManager(t *testing.T, s *Server) *manager {
	t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	m := &manager{newTestPasskey(t), auth.RandomToken(20)}
	s.change(t, store.Change{AddUser: &store.User{
		ID: "mia", Name: "Mia", Email: "mia@example.com", Phone: "1", Handle: "mia", PasswordHash: hash, TOTPSecret: m.secret,
		Networks: []string{store.NetworkRHA68}, RHA68Handle: "R-mia",
		Grants: []store.Grant{
			{Scope: store.ScopeCluster, Right: store.RightClusterManager},
			{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager},
		},
	}})
	// The first passkey needs a one-time code.
	cookie := testSession(t, s, "mia")
	o := webOK(t, s, "/api/admin/passkeys/options", cookie, map[string]any{})
	body := map[string]any{
		"id": m.key.id, "key": m.key.public(t), "authData": authData("localhost", m.key.id),
		"clientData": clientData("webauthn.create", unbase64(t, o["challenge"]), "https://localhost"), "name": "Key", "code": "000000",
	}
	if code, _, _ := webCall(t, s, "/api/admin/passkeys", cookie, body); code == http.StatusOK {
		t.Fatal("a passkey was added without the right one-time code")
	}
	body["code"] = auth.TOTPCode(m.secret, time.Now())
	webOK(t, s, "/api/admin/passkeys", cookie, body)
	return m
}

// signIn signs in with the passkey alone.
func (m *manager) signIn(t *testing.T, s *Server) string {
	t.Helper()
	o := webOK(t, s, "/api/passkey/options", "", map[string]any{})
	code, answer, cookie := webCall(t, s, "/api/passkey/login", "", map[string]any{
		"answer": m.key.sign(t, unbase64(t, o["challenge"])), "device": "Test",
	})
	if code != http.StatusOK {
		t.Fatalf("passkey: %d %v", code, answer)
	}
	return cookie
}

func setupCall(t *testing.T, st *setup, body map[string]any) (int, map[string]any) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/setup/join", bytes.NewReader(b))
	r.Header.Set("X-Setup-Token", st.token)
	st.guard(st.join)(w, r)
	var answer map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	return w.Code, answer
}

// twoNodes is a cluster of a main control node and another one.
type twoNodes struct {
	main, other *Server
	stopOther   func()
	stopMain    func()
	manager     *manager
	gate        *gate // between them
}

func startTwo(t *testing.T) *twoNodes {
	t.Helper()
	c := &twoNodes{main: newServer(t, "test", t.TempDir())}
	c.gate = newGate(t, c.main.cfg.NodeAddr)
	c.main.cfg.NodeHost = c.gate.l.Addr().String()
	c.main.found(t)
	c.stopMain = c.main.start(t)
	c.manager = addManager(t, c.main)
	c.other = newServer(t, "two", t.TempDir())
	c.join(t, c.other)
	c.stopOther = c.other.start(t)
	c.waitUp(t)
	return c
}

// join lets a manager add a control node, as the two pages do.
func (c *twoNodes) join(t *testing.T, s *Server) {
	t.Helper()
	cookie := c.manager.signIn(t, c.main)
	code := webOK(t, c.main, "/api/admin/control/invite", cookie, map[string]any{})["code"]
	st := &setup{s: s, token: "x"}
	var waiting map[string]any
	eventually(t, "the new control node asks to join", func() bool {
		status, a := setupCall(t, st, map[string]any{"code": code})
		waiting = a
		return status == http.StatusOK
	})
	if waiting["joined"] != false || waiting["cluster"] != "Test" {
		t.Fatalf("the new control node got in without approval: %v", waiting)
	}
	view := c.main.viewCluster(c.main.store.State())
	if view.Join == nil || view.Join.Fingerprint != waiting["fingerprint"] || view.Join.Name != s.cfg.Name {
		t.Fatalf("the manager sees %+v, the new control node %v", view.Join, waiting)
	}
	o := webOK(t, c.main, "/api/admin/control/challenge", cookie, map[string]any{"approve": waiting["fingerprint"]})
	webOK(t, c.main, "/api/admin/control/approve", cookie, map[string]any{
		"fingerprint": waiting["fingerprint"], "answer": c.manager.key.sign(t, unbase64(t, o["challenge"])),
	})
	if status, a := setupCall(t, st, map[string]any{"code": code}); status != http.StatusOK || a["joined"] != true {
		t.Fatalf("not joined: %d %v", status, a)
	}
	s.syncHub()
}

func (c *twoNodes) waitUp(t *testing.T) {
	t.Helper()
	eventuallyIn(t, 15*time.Second, "the control nodes are connected", func() bool { return c.main.linked() && c.other.linked() })
	eventually(t, "the logs are equal", func() bool { return sameLog(c.main, c.other) })
}

func sameLog(a, b *Server) bool {
	n, h := a.store.Position()
	m, i := b.store.Position()
	return n == m && bytes.Equal(h, i)
}

func eventuallyIn(t *testing.T, limit time.Duration, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("did not happen: %s", what)
}

func TestAControlNodeJoinsAndCopiesTheConfiguration(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	eventually(t, "a new user is copied", func() bool { _, ok := c.other.store.State().Users["anna"]; return ok })
	if err := c.other.store.Commit("x", store.Change{AddTalkgroup: &store.Talkgroup{ID: "x", Name: "X", Network: "TEST"}}, nil); err == nil {
		t.Error("a control node that is not the main one changed the configuration")
	}
	// The same password works there.
	if anna := dialDispatcher(t, c.other, "anna"); anna.talkgroup().ID != "tg" {
		t.Error("no talkgroup on the other control node")
	}
	eventually(t, "the main control node shows the dispatcher", func() bool { return len(c.main.elsewhere().Terminals) == 1 })
	// The connection is made again after a break, with what changed meanwhile.
	c.gate.set(true, false)
	eventually(t, "the break is noticed", func() bool { return !c.main.linked() && !c.other.linked() })
	addDispatcher(t, c.main, "bo")
	c.gate.set(false, false)
	c.waitUp(t)
	if _, ok := c.other.store.State().Users["bo"]; !ok {
		t.Error("a user added during the break is missing")
	}
}

func TestAJoinCodeWorksForOneControlNode(t *testing.T) {
	t.Parallel()
	s, _ := startServer(t)
	m := addManager(t, s)
	weak := testSession(t, s, "mia")
	if code, a, _ := webCall(t, s, "/api/admin/control/invite", weak, map[string]any{}); code == http.StatusOK || a["passkey"] != true {
		t.Errorf("a sign-in with a password manages the cluster although the manager has a passkey: %d %v", code, a)
	}
	cookie := m.signIn(t, s)
	code := webOK(t, s, "/api/admin/control/invite", cookie, map[string]any{})["code"].(string)
	first, second := newServer(t, "two", t.TempDir()), newServer(t, "three", t.TempDir())
	ask := func(s *Server, code string) (int, map[string]any) {
		return setupCall(t, &setup{s: s, token: "x"}, map[string]any{"code": code})
	}
	eventually(t, "the first asks", func() bool { status, _ := ask(first, code); return status == http.StatusOK })
	if status, _ := ask(second, code); status == http.StatusOK {
		t.Error("two control nodes used the same join code")
	}
	fingerprint := store.Fingerprint(first.id.ca.Raw)
	o := webOK(t, s, "/api/admin/control/challenge", cookie, map[string]any{"approve": fingerprint})
	challenge := unbase64(t, o["challenge"])
	for name, answer := range map[string]auth.PasskeyAnswer{
		"another passkey":   (&testPasskey{id: m.key.id, key: newTestPasskey(t).key}).sign(t, challenge),
		"another challenge": m.key.sign(t, []byte("x")),
	} {
		if status, _, _ := webCall(t, s, "/api/admin/control/approve", cookie, map[string]any{"fingerprint": fingerprint, "answer": answer}); status == http.StatusOK {
			t.Errorf("approved with %s", name)
		}
	}
	if status, _ := ask(first, code); status != http.StatusOK || len(first.store.State().Users) != 0 {
		t.Error("the configuration went to a control node that is not approved")
	}
	webOK(t, s, "/api/admin/control/cancel", cookie, map[string]any{})
	if status, _ := ask(first, code); status == http.StatusOK {
		t.Error("a cancelled join code works")
	}
	// A code that names another cluster's key must not be followed.
	i, err := link.ParseInvitation(webOK(t, s, "/api/admin/control/invite", cookie, map[string]any{})["code"].(string))
	if err != nil {
		t.Fatal(err)
	}
	i.CAHash = make([]byte, 32)
	if status, a := ask(first, i.String()); status == http.StatusOK || !strings.Contains(a["error"].(string), "not the control node") {
		t.Errorf("joined an impostor: %v", a)
	}
}

func TestOnlyMembersConnect(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	try := func(signer *identity, name string) int {
		cert, err := signer.controlCert(name)
		if err != nil {
			t.Fatal(err)
		}
		pool := x509.NewCertPool()
		pool.AddCert(c.main.id.ca)
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13, ServerName: link.ServerName, RootCAs: pool, Certificates: []tls.Certificate{*cert},
		}}}
		conn, res, err := websocket.Dial(t.Context(), "wss://"+c.main.cfg.NodeAddr+link.ClusterPath, &websocket.DialOptions{HTTPClient: client}) //nolint:bodyclose // the library closes it
		if err == nil {
			_ = conn.CloseNow()
			return http.StatusSwitchingProtocols
		}
		if res == nil {
			return 0
		}
		return res.StatusCode
	}
	stranger, err := loadIdentity(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := try(stranger, "two"); got == http.StatusSwitchingProtocols {
		t.Error("a stranger connected as a control node")
	}
	if got := try(c.other.id, "test"); got != http.StatusForbidden {
		t.Errorf("a control node connected in the name of another one: %d", got)
	}
}

func TestSpeechCrossesControlNodes(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	near, far := startNode(t, c.main, "r1", time.Minute), joinUser(t, c.main, "user:boss:1")
	addDispatcher(t, c.main, "anna")
	addDispatcher(t, c.main, "bo")
	eventually(t, "the users are copied", func() bool { return sameLog(c.main, c.other) })
	anna, bo := dialDispatcher(t, c.other, "anna"), dialDispatcher(t, c.main, "bo")

	// A dispatcher on the other control node talks through a radio on this one.
	anna.ptt(true)
	eventually(t, "anna may talk", func() bool { return anna.talkgroup().Mine })
	eventually(t, "the radio transmits", near.PTT)
	eventually(t, "bo sees anna", func() bool { return bo.talkgroup().Talker == "anna (R-anna)" })
	before, own := far.count(), anna.heardPackets()
	anna.speak(500 * time.Millisecond)
	if got := far.count() - before; got < 15 {
		t.Errorf("heard %d packets, want about 25", got)
	}
	if anna.heardPackets() != own {
		t.Error("anna heard their own voice")
	}
	anna.ptt(false)
	eventually(t, "the radio stops", func() bool { return !near.PTT() })

	// And the other way round.
	bo.ptt(true)
	eventually(t, "anna sees bo", func() bool { return anna.talkgroup().Talker == "bo (R-bo)" })
	own = anna.heardPackets()
	bo.speak(500 * time.Millisecond)
	if got := anna.heardPackets() - own; got < 15 {
		t.Errorf("anna heard %d packets, want about 25", got)
	}
	// One talker at a time in the whole cluster.
	anna.ptt(true)
	eventually(t, "anna is refused", func() bool { anna.mu.Lock(); defer anna.mu.Unlock(); return anna.denied != "" })
	bo.ptt(false)
	eventually(t, "the talkgroup is free", func() bool { return anna.talkgroup().Talker == "" })

	// The radio is seen and heard on the other control node.
	eventually(t, "anna sees the radio", func() bool {
		tg := anna.talkgroup()
		return len(tg.Radios) == 1 && tg.Radios[0].Online && tg.Radios[0].DeviceOK
	})
	if x := anna.talkgroup().Terminals; len(x) != 2 {
		t.Errorf("anna sees %d terminals, want 2", len(x))
	}
}

// Both press at the same time. The main control node decides, and both agree.
func TestTheMainControlNodeDecidesWhoTalks(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	addDispatcher(t, c.main, "bo")
	eventually(t, "the users are copied", func() bool { return sameLog(c.main, c.other) })
	joinUser(t, c.other, "user:anna:1")
	joinUser(t, c.main, "user:bo:1")
	time.Sleep(300 * time.Millisecond)
	for range 10 {
		c.gate.set(false, true) // neither side hears of the other in time
		stopA, stopB := talk(t, c.other, "user:anna:1"), talk(t, c.main, "user:bo:1")
		c.gate.set(false, false)
		eventually(t, "both agree on bo", func() bool {
			return c.other.hubFloor() == "@test:user:bo:1" && c.main.hubFloor() == "user:bo:1"
		})
		stopA()
		stopB()
		c.main.hub.Release("tg", "user:bo:1")
		eventually(t, "nobody talks", func() bool { return c.other.hubFloor() == "" && c.main.hubFloor() == "" })
	}
}

func (s *Server) hubFloor() string {
	for _, l := range s.cluster.list() {
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.floors["tg"].Member
	}
	return "no link"
}

// No stuck transmitter: whatever happens to the connection between the control
// nodes, a radio stops.
func TestABreakBetweenControlNodesEndsATransmission(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	sim := startNode(t, c.main, "r1", time.Minute)
	addDispatcher(t, c.main, "anna")
	eventually(t, "the user is copied", func() bool { return sameLog(c.main, c.other) })
	joinUser(t, c.other, "user:anna:1")
	for name, breakIt := range map[string]func(){
		"cut":    func() { c.gate.set(true, false) },
		"frozen": func() { c.gate.set(false, true) },
	} {
		c.waitUp(t)
		time.Sleep(300 * time.Millisecond) // the connection has to prove itself first
		stop := talk(t, c.other, "user:anna:1")
		eventually(t, "the radio transmits", sim.PTT)
		breakIt()
		start := time.Now()
		eventually(t, "the radio stops", func() bool { return !sim.PTT() })
		if d := time.Since(start); d > 1500*time.Millisecond {
			t.Errorf("%s: the radio went on for %v", name, d)
		}
		// What was held up must not start the transmitter again.
		c.gate.set(false, false)
		stop()
		c.other.hub.Release("tg", "user:anna:1")
		time.Sleep(300 * time.Millisecond)
		if sim.PTT() {
			t.Errorf("%s: late traffic keyed the radio", name)
		}
	}
}

// A control node gets no more from the main one than its users may do.
func TestAnotherControlNodeCannotTalkForAnyone(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	sim := startNode(t, c.main, "r1", time.Minute)
	c.main.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: "ham", Name: "Ham", Network: store.NetworkHAM}})
	addDispatcher(t, c.main, "anna")
	eventually(t, "copied", func() bool { return sameLog(c.main, c.other) })
	for _, member := range []string{
		"@two:user:boss:1",  // may not talk here
		"@test:user:anna:1", // is not on that control node
		"@two:user:nobody:1", "@two:radio:nothing", "@two:parrot", "user:anna:1", "",
	} {
		if _, _, ok := c.main.remoteMember(link.Turn{Talkgroup: "tg", Member: member}); ok && strings.HasPrefix(member, "@two:") {
			t.Errorf("%s may talk", member)
		}
		for _, l := range c.main.cluster.list() {
			l.decide(map[string]link.Turn{"tg": {Talkgroup: "tg", Spurt: 1, Member: member}})
		}
		if sim.PTT() || c.main.hubFloor() != "" {
			t.Errorf("%s talks", member)
		}
	}
	if m, _, ok := c.main.remoteMember(link.Turn{Talkgroup: "ham", Member: "@two:user:anna:1"}); ok {
		t.Errorf("a user talks in another network type: %+v", m)
	}
}

func TestSeparateSidesOfABreakWorkAlone(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	addDispatcher(t, c.main, "bo")
	c.main.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: "echo", Name: "Echo", Network: "TEST"}})
	c.main.change(t, store.Change{SetParrot: &store.Parrot{Talkgroup: "echo", On: true}})
	eventually(t, "copied", func() bool { return sameLog(c.main, c.other) })
	eventually(t, "one parrot", func() bool { return c.main.hasParrot() && !c.other.hasParrot() })
	c.gate.set(true, false)
	eventually(t, "a parrot on both sides", func() bool { return c.main.hasParrot() && c.other.hasParrot() })
	anna, bo := dialDispatcher(t, c.other, "anna"), dialDispatcher(t, c.main, "bo")
	anna.ptt(true)
	bo.ptt(true)
	eventually(t, "both talk", func() bool { return anna.talkgroup().Mine && bo.talkgroup().Mine })
	anna.ptt(false)
	bo.ptt(false)

	// A manager blocks a user on the side without the main control node.
	cookie := c.manager.signIn(t, c.other)
	webOK(t, c.other, "/api/admin/users/disable", cookie, map[string]any{"user": "bo", "disabled": true})
	if status, _, _ := webCall(t, c.other, "/api/login", "", signInAs("bo", "")); status == http.StatusOK {
		t.Error("a blocked user signed in")
	}
	if status, _, _ := webCall(t, c.other, "/api/admin/users/disable", cookie, map[string]any{"user": "mia2", "disabled": true}); status == http.StatusOK {
		t.Error("blocked nobody")
	}
	if c.main.store.State().Users["bo"].Disabled {
		t.Error("the main control node cannot know yet")
	}
	c.gate.set(false, false)
	c.waitUp(t)
	eventually(t, "the user is disabled everywhere", func() bool {
		return c.main.store.State().Users["bo"].Disabled && len(c.other.store.Blocked()) == 0 && c.other.store.State().Users["bo"].Disabled
	})
	// Enabling again works, so the block does not come back.
	c.main.change(t, store.Change{SetDisabled: &store.Disable{User: "bo"}})
	eventually(t, "enabled everywhere", func() bool { return !c.other.store.State().Users["bo"].Disabled })
}

func (s *Server) hasParrot() bool {
	_, err := s.hub.Talk("echo", parrotID, 0)
	s.hub.Release("echo", parrotID)
	return err == nil
}

func takeOverOn(t *testing.T, s *Server, cookie string, key ed25519.PrivateKey) int {
	t.Helper()
	o := webOK(t, s, "/api/admin/control/challenge", cookie, map[string]any{"takeOver": true})
	status, _, _ := webCall(t, s, "/api/admin/control/takeover", cookie, map[string]any{
		"term": o["term"], "signature": ed25519.Sign(key, unbase64(t, o["statement"])),
	})
	return status
}

func TestTheRecoveryKeyMovesTheMainRole(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	c.gate.set(true, false)
	eventually(t, "the break is noticed", func() bool { return !c.other.linked() })
	// The old main one goes on, and makes a change that is lost.
	c.main.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: "lost", Name: "Lost", Network: "TEST"}})
	cookie := c.manager.signIn(t, c.other)
	if takeOverOn(t, c.other, cookie, ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, 32))) == http.StatusOK || c.other.store.IsMain() {
		t.Fatal("took over without the recovery key")
	}
	if status := takeOverOn(t, c.other, cookie, recoveryKey); status != http.StatusOK {
		t.Fatalf("taking over: %d", status)
	}
	c.other.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: "new", Name: "New", Network: "TEST"}})
	// The new main one finds the old one, which gives way and copies the log.
	c.gate.set(false, false)
	poke(c.other.cluster.changed)
	c.waitUp(t)
	st := c.main.store.State()
	if _, ok := st.Talkgroups["new"]; !ok || c.main.store.IsMain() || st.Main != "two" {
		t.Errorf("the old main control node did not give way: main %q", st.Main)
	}
	if _, ok := st.Talkgroups["lost"]; ok {
		t.Error("the change that the new main one never got is still there")
	}
	c.main.refusesChanges(t)
}

// refusesChanges checks that the control node refuses to make changes.
func (s *Server) refusesChanges(t *testing.T) {
	t.Helper()
	if err := s.store.Commit("x", store.Change{AddTalkgroup: &store.Talkgroup{ID: "y", Name: "Y", Network: "TEST"}}, nil); err == nil {
		t.Error("the old main control node still makes changes")
	}
}

func TestTheMainControlNodeGetsChangesBackAfterAnOldBackup(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	c.stopMain()
	dir := c.main.cfg.Dir
	old, err := os.ReadFile(filepath.Join(dir, "lfmconnect.db")) //nolint:gosec // a test folder
	if err != nil {
		t.Fatal(err)
	}
	run := func() {
		cfg := c.main.cfg
		cfg.MediaPort = freePort(t, "udp") // the old one closes with the process
		s, err := New(cfg, c.main.log)
		if err != nil {
			t.Fatal(err)
		}
		c.main = s
		c.stopMain = s.start(t)
	}
	run()
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	c.stopMain()
	if err := os.WriteFile(filepath.Join(dir, "lfmconnect.db"), old, 0o600); err != nil { //nolint:gosec // a test folder
		t.Fatal(err)
	}
	run()
	if _, ok := c.main.store.State().Users["anna"]; ok {
		t.Fatal("the backup is not old")
	}
	c.waitUp(t)
	if _, ok := c.main.store.State().Users["anna"]; !ok || !c.main.store.IsMain() {
		t.Error("the main control node did not get the change back")
	}
}

func TestARemovedControlNodeStops(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	token := testSession(t, c.other, "anna")
	cookie := c.manager.signIn(t, c.main)
	o := webOK(t, c.main, "/api/admin/control/challenge", cookie, map[string]any{"remove": "two"})
	webOK(t, c.main, "/api/admin/control/remove", cookie, map[string]any{"name": "two", "answer": c.manager.key.sign(t, unbase64(t, o["challenge"]))})
	eventually(t, "the control node knows that it is out", func() bool { return c.other.removed(c.other.store.State()) })
	eventually(t, "the connection ends", func() bool { return !c.main.linked() })
	if status, _, _ := webCall(t, c.other, "/api/admin/control/invite", token, map[string]any{}); status != http.StatusUnauthorized {
		t.Errorf("a removed control node still accepts users: %d", status)
	}
	if len(c.main.store.State().Members()) != 1 || len(c.main.controlNodes(c.main.store.State())) != 0 {
		t.Error("the removed control node is still listed")
	}
}

// callPass uses a pass as a page of another control node does.
func callPass(t *testing.T, s *Server, origin, pass string) (int, string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"pass": pass}) //nolint:errchkjson // strings only
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/pass", bytes.NewReader(b))
	r.Header.Set("Origin", origin)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	s.webHandler().ServeHTTP(w, r)
	b, _ = io.ReadAll(w.Body)
	var a map[string]string
	_ = json.Unmarshal(b, &a)
	return w.Code, a["ticket"]
}

func TestASignInContinuesOnAnotherControlNode(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	anna := dialDispatcher(t, c.main, "anna")
	eventually(t, "anna gets a pass and the list", func() bool {
		anna.mu.Lock()
		defer anna.mu.Unlock()
		return anna.pass != "" && len(anna.state.ControlNodes) == 2 && anna.state.ControlNodes[1].Online
	})
	pass, web := anna.pass, c.main.webAddress()
	if status, _ := callPass(t, c.other, "https://evil.example.com", pass); status == http.StatusOK {
		t.Error("a page of a stranger used a pass")
	}
	if status, _ := callPass(t, c.other, web, pass[:len(pass)-8]+"AAAAAAAA"); status == http.StatusOK {
		t.Error("a damaged pass works")
	}
	c.stopMain()
	status, ticket := callPass(t, c.other, web, pass)
	if status != http.StatusOK || ticket == "" {
		t.Fatalf("pass: %d", status)
	}
	options := func() *websocket.DialOptions {
		return &websocket.DialOptions{
			HTTPHeader: http.Header{"Origin": {web}},
			HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}, //nolint:gosec // a test certificate
		}
	}
	address := "https://" + c.other.cfg.WebAddr + "/ws?ticket=" + ticket
	moved := dialWith(t, address, "anna", options())
	moved.ptt(true)
	eventually(t, "anna talks on the other control node", func() bool { return moved.talkgroup().Mine })
	if conn, _, err := websocket.Dial(t.Context(), address, options()); err == nil { //nolint:bodyclose // no body on success
		_ = conn.CloseNow()
		t.Error("a ticket worked twice")
	}
	// An ended sign-in stays ended.
	if _, err := c.other.endSession(c.other.sessions.List()[0].ID); err != nil {
		t.Fatal(err)
	}
	if status, _ := callPass(t, c.other, web, pass); status == http.StatusOK {
		t.Error("an ended sign-in came back")
	}
}

func TestASignInEndsOnEveryControlNode(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	addDispatcher(t, c.main, "anna")
	c.waitUp(t)
	sess := auth.Session{User: "anna", Device: "Test"}
	_, sess, err := c.main.sessions.Create(sess)
	if err != nil {
		t.Fatal(err)
	}
	if status, _ := callPass(t, c.other, c.main.webAddress(), c.main.newPass(sess)); status != http.StatusOK {
		t.Fatalf("pass: %d", status)
	}
	if _, err := c.main.endSession(sess.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the sign-in ends on the other one", func() bool { return !c.other.sessions.Active(sess.ID) })
	// A pass from before a new password does not work either.
	_, sess, err = c.main.sessions.Create(auth.Session{User: "anna", Device: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	pass := c.main.newPass(sess)
	c.main.change(t, store.Change{Reinvite: &store.Invite{User: "anna", TokenHash: []byte("x"), Expires: time.Now().Add(time.Hour)}})
	c.main.change(t, store.Change{AcceptInvite: &store.Accept{User: "anna", PasswordHash: "new"}})
	c.waitUp(t)
	if status, _ := callPass(t, c.other, c.main.webAddress(), pass); status == http.StatusOK {
		t.Error("a pass works after the password was changed")
	}
}

// A radio node goes on to another control node when its own is gone, and its
// radio works there. It never transmits for two control nodes.
func TestARadioNodeMovesToAnotherControlNode(t *testing.T) {
	t.Parallel()
	c := startTwo(t)
	hw := startComputer(t, c.main, "r1", time.Minute)
	c.main.change(t, store.Change{AddRadio: &store.Radio{
		ID: "r1", Name: "r1", Network: store.NetworkRHA68, Talkgroup: "tg", Node: "r1", Interface: onCard("a"),
	}})
	c.main.waitRadio(t, "r1")
	c.waitUp(t)
	joinUser(t, c.main, "user:boss:1")
	joinUser(t, c.other, "user:mia:1")
	eventually(t, "the node has the list", func() bool {
		c.main.mu.Lock()
		defer c.main.mu.Unlock()
		return c.main.nodes["r1"] != nil && c.main.nodes["r1"].snapshot().Roams
	})
	time.Sleep(300 * time.Millisecond)
	stop := talk(t, c.main, "user:boss:1")
	sim := hw.sim("a")
	eventually(t, "the radio transmits", sim.PTT)
	c.stopMain()
	eventually(t, "the radio stops", func() bool { return !sim.PTT() })
	stop()
	eventuallyIn(t, 15*time.Second, "the radio is on the other control node", func() bool {
		_, status, ok := c.other.radioStatus("r1")
		return ok && status.DeviceOK
	})
	stop = talk(t, c.other, "user:mia:1")
	eventually(t, "the radio transmits for the other control node", hw.sim("a").PTT)
	stop()
	c.other.hub.Release("tg", "user:mia:1")
	eventually(t, "the radio stops again", func() bool { return !hw.sim("a").PTT() })
}
