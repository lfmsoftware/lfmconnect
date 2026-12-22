// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/node"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// twoRadios runs one node with an RHA68 radio on card a and a HAM radio on
// card b.
func twoRadios(t *testing.T) (*Server, *testHardware) {
	t.Helper()
	s, _ := startServer(t)
	s.change(t, store.Change{AddTalkgroup: &store.Talkgroup{ID: "ham", Name: "Ham", Network: store.NetworkHAM}})
	eventually(t, "the talkgroup is ready", func() bool { _, err := s.hub.Talk("ham", "nobody", 0); return err != nil })
	hw := startComputer(t, s, "n", time.Minute)
	s.change(t, store.Change{AddRadio: &store.Radio{ID: "ra", Name: "RA", Network: store.NetworkRHA68, Talkgroup: "tg", Node: "n", Interface: onCard("a")}})
	s.change(t, store.Change{AddRadio: &store.Radio{ID: "rb", Name: "RB", Network: store.NetworkHAM, Talkgroup: "ham", Node: "n", Interface: onCard("b")}})
	s.waitRadio(t, "ra")
	s.waitRadio(t, "rb")
	return s, hw
}

func TestNetworkTypesStayApartOnOneNode(t *testing.T) {
	s, hw := twoRadios(t)
	u := joinUser(t, s, "u")
	hw.sim("b").Call(true)
	eventually(t, "the HAM radio receives", func() bool { _, st, _ := s.radioStatus("rb"); return st.Receiving })
	time.Sleep(400 * time.Millisecond)
	if _, keyed := hw.sim("a").Transmitted(); keyed != 0 || u.count() != 0 {
		t.Errorf("a HAM call reached RHA68: keyed %d times, %d packets", keyed, u.count())
	}
	hw.sim("b").Call(false)
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the RHA68 radio is keyed", hw.sim("a").PTT)
	if hw.sim("b").PTT() {
		t.Error("RHA68 speech keyed the HAM radio")
	}
}

func TestOneLostCardLeavesTheOtherRadioRunning(t *testing.T) {
	s, hw := twoRadios(t)
	hw.sim("b").LoseDevice(true)
	eventually(t, "the lost card is reported", func() bool { _, st, _ := s.radioStatus("rb"); return !st.DeviceOK })
	joinUser(t, s, "u")
	stop := talk(t, s, "u")
	defer stop()
	eventually(t, "the other radio is keyed", hw.sim("a").PTT)
}

func TestChangingAnInterfaceReleasesPTTFirst(t *testing.T) {
	s, hw := twoRadios(t)
	joinUser(t, s, "u")
	old := hw.sim("a")
	stop := talk(t, s, "u")
	eventually(t, "the radio is keyed", old.PTT)
	stop()
	set := onCard("a")
	set.TXLevel = 30
	s.change(t, store.Change{SetInterface: &store.Interface{Radio: "ra", Settings: *set}})
	eventually(t, "PTT is released", func() bool { return !old.PTT() })
	eventually(t, "the radio runs with a newly opened card", func() bool { return hw.sim("a") != old })
	s.waitRadio(t, "ra")

	before := hw.sim("a")
	s.change(t, store.Change{RemoveRadio: &store.Remove{ID: "ra"}})
	eventually(t, "the removed radio is disconnected", func() bool { _, _, ok := s.radioStatus("ra"); return !ok })
	if before.PTT() {
		t.Error("the removed radio still transmits")
	}
	if _, _, ok := s.radioStatus("rb"); !ok {
		t.Error("the other radio was disconnected too")
	}
}

func TestReplacingANodeCutsAllItsRadios(t *testing.T) {
	s, _ := twoRadios(t)
	s.testCode(t, "n")
	eventually(t, "both radios are disconnected", func() bool {
		_, _, a := s.radioStatus("ra")
		_, _, b := s.radioStatus("rb")
		s.mu.Lock()
		defer s.mu.Unlock()
		return !a && !b && len(s.nodes) == 0
	})
}

func TestANodeCannotRunAnotherNodesRadio(t *testing.T) {
	s, _ := twoRadios(t)
	id := enrolled(t, s, "other")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sim := radio.NewSim(radio.SimOptions{})
	defer func() { _ = sim.Close() }()
	thief, err := node.NewAgent(id, "ra", sim, time.Minute, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	rightful := s.radios["ra"]
	s.mu.Unlock()
	go func() { _ = thief.Run(ctx) }()
	time.Sleep(500 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.radios["ra"] != rightful {
		t.Error("another node took over the radio")
	}
}

func enrolled(t *testing.T, s *Server, nodeID string) *node.Identity {
	t.Helper()
	s.change(t, store.Change{AddNode: &store.Node{ID: nodeID, Name: nodeID}})
	id, err := node.Enrol(t.Context(), t.TempDir(), s.testCode(t, nodeID))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// A node from v0.1 connects without naming its radio.
func TestOldNodesStillConnect(t *testing.T) {
	s, _ := startServer(t)
	s.change(t, store.Change{AddRadio: &store.Radio{ID: "old", Name: "Old", Network: store.NetworkRHA68, Talkgroup: "tg"}})
	code := s.testCode(t, "old")
	var (
		id  *node.Identity
		err error
	)
	eventually(t, "the node enrols", func() bool { id, err = node.Enrol(t.Context(), t.TempDir(), code); return err == nil })
	key, err := link.ParseKey([]byte(id.Key))
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // only the control node's side is tested here
		Certificates:       []tls.Certificate{{Certificate: [][]byte{id.Certificate}, PrivateKey: key}},
	}}}
	conn, _, err := websocket.Dial(t.Context(), "wss://"+id.Address+link.NodePath, &websocket.DialOptions{HTTPClient: client}) //nolint:bodyclose // closed with the connection
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()
	hello, _ := json.Marshal(link.FromNode{Hello: &link.Hello{Version: "v0.1.3", Capabilities: radio.Capabilities{Driver: "simulated", Channels: 7}}})
	if err := conn.Write(t.Context(), websocket.MessageText, hello); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the old node is connected", func() bool { h, _, ok := s.radioStatus("old"); return ok && h.Version == "v0.1.3" })
}

func adminCall(t *testing.T, s *Server, method, path, body string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, "https://example.com"+path, strings.NewReader(body))
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: testSession(t, s, "radios")}) //nolint:gosec // a request cookie has no attributes
	w := httptest.NewRecorder()
	s.webHandler().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestRadiosAreSetUpFromTheManagementPage(t *testing.T) {
	s, _ := startServer(t)
	s.change(t, store.Change{AddUser: &store.User{
		ID: "radios", Name: "R", Email: "r@example.com", Phone: "1", Handle: "radios", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightRadioNodeManager}},
	}})
	hw := startComputer(t, s, "n", time.Minute)
	good := `{"node":"n","name":"Hill","talkgroup":"tg","interface":{"card":"a","profile":"rim-lite","rxLevel":50,"txLevel":20}}`
	if c, b := adminCall(t, s, "POST", "/api/admin/radios", strings.Replace(good, "rim-lite", "unknown", 1)); c == http.StatusOK {
		t.Errorf("an unknown kind of card was accepted: %s", b)
	}
	c, b := adminCall(t, s, "POST", "/api/admin/radios", good)
	if c != http.StatusOK {
		t.Fatalf("adding a radio: %d %s", c, b)
	}
	var added struct{ ID string }
	if err := json.Unmarshal([]byte(b), &added); err != nil {
		t.Fatal(err)
	}
	if c, _ := adminCall(t, s, "POST", "/api/admin/radios", good); c == http.StatusOK {
		t.Error("two radios got the same card")
	}
	s.waitRadio(t, added.ID)
	sim := hw.sim("a")
	sim.Call(true)
	eventually(t, "the readings show the call", func() bool {
		_, b := adminCall(t, s, "GET", "/api/admin/nodes/live?node=n", "")
		var st link.NodeState
		return json.Unmarshal([]byte(b), &st) == nil && len(st.Radios) == 1 && st.Radios[0].Squelch && st.Radios[0].Level > -20
	})
	if c, _ := adminCall(t, s, "POST", "/api/admin/radios/test", `{"radio":"`+added.ID+`"}`); c == http.StatusOK {
		t.Error("a test transmission started over a call")
	}
	sim.Call(false)
	eventually(t, "the call is over", func() bool { _, st, _ := s.radioStatus(added.ID); return !st.Receiving })
	if c, b := adminCall(t, s, "POST", "/api/admin/radios/test", `{"radio":"`+added.ID+`"}`); c != http.StatusOK {
		t.Fatalf("test transmission: %d %s", c, b)
	}
	eventually(t, "the test keys the radio", sim.PTT)
	c, b = adminCall(t, s, "GET", "/api/admin/nodes/report?node=n", "")
	if c != http.StatusOK || !strings.Contains(b, "transmit level 20") || strings.Contains(b, "Hill") {
		t.Errorf("report: %d %s", c, b)
	}
	// Somebody who talks ends the test, and the radio carries their voice.
	joinUser(t, s, "u")
	stop := talk(t, s, "u")
	time.Sleep(300 * time.Millisecond)
	if !sim.PTT() {
		t.Error("speech does not take over from the test")
	}
	stop()
	s.hub.Release("tg", "u")
	eventually(t, "the radio is released", func() bool { return !sim.PTT() })
	time.Sleep(300 * time.Millisecond)
	if sim.PTT() {
		t.Error("the test went on after the speech")
	}
}
