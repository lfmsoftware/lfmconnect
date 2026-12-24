// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// webCall sends a request as a page does, and returns the answer and the
// session cookie that came with it.
func webCall(t *testing.T, s *Server, path, cookie string, body map[string]any) (code int, answer map[string]any, session string) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(string(b)))
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie}) //nolint:gosec // a request has no cookie settings
	}
	w := httptest.NewRecorder()
	s.webHandler().ServeHTTP(w, r)
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil {
		t.Fatalf("%s: %q", path, w.Body)
	}
	res := w.Result()
	defer func() { _ = res.Body.Close() }()
	for _, c := range res.Cookies() {
		session = c.Value
	}
	return w.Code, answer, session
}

func signInAs(name, code string) map[string]any {
	return map[string]any{"name": name, "password": testPassword, "code": code}
}

// scan reads the key as an authenticator app does, and returns its code now.
func scan(t *testing.T, answer map[string]any) string {
	t.Helper()
	text, _ := answer["secret"].(string)
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(text)
	if err != nil || len(secret) != 20 {
		t.Fatalf("no usable key: %v", answer)
	}
	return auth.TOTPCode(secret, time.Now())
}

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestAManagerCanRequireAnAuthenticatorApp(t *testing.T) {
	s, _ := startServer(t)
	s.change(t, store.Change{AddUser: &store.User{
		ID: "carl", Name: "C", Email: "carl@example.com", Phone: "1", Handle: "carl", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}})
	carl := testSession(t, s, "carl")
	code, answer, _ := webCall(t, s, "/api/admin/users", carl, map[string]any{
		"name": "Anna", "email": "anna@example.com", "phone": "1", "handle": "anna", "networks": []string{"TEST"},
		"role": "operator", "scope": "cluster", "requireAuthenticator": true,
	})
	if code != http.StatusOK {
		t.Fatalf("adding an operator: %d %v", code, answer)
	}
	code, answer, _ = webCall(t, s, "/api/invite", "", map[string]any{"token": answer["invite"], "password": testPassword})
	if code != http.StatusOK || answer["handle"] != "anna" || answer["mustUseAuthenticator"] != true {
		t.Fatalf("using the invitation: %d %v", code, answer)
	}

	code, answer, session := webCall(t, s, "/api/login", "", signInAs("anna", ""))
	if code != http.StatusForbidden || answer["setUpAuthenticator"] != true || session != "" {
		t.Fatalf("signing in without the app: %d %v", code, answer)
	}
	if code, _, _ = webCall(t, s, "/api/authenticator", "", map[string]any{"name": "anna", "password": "not her password"}); code != http.StatusUnauthorized {
		t.Errorf("a key without the password: %d", code)
	}
	if code, _, _ = webCall(t, s, "/api/authenticator", "", signInAs("anna", "123456")); code != http.StatusConflict {
		t.Errorf("a code before the key: %d", code)
	}
	_, key, _ := webCall(t, s, "/api/authenticator", "", signInAs("anna", ""))
	now := scan(t, key)
	if code, _, session = webCall(t, s, "/api/authenticator", "", signInAs("anna", wrong(now))); code != http.StatusBadRequest || session != "" {
		t.Errorf("a wrong code: %d", code)
	}
	code, answer, session = webCall(t, s, "/api/authenticator", "", signInAs("anna", scan(t, key)))
	if code != http.StatusOK || session == "" {
		t.Fatalf("setting up the app: %d %v", code, answer)
	}
	if code, answer, session = webCall(t, s, "/api/login", "", signInAs("anna", "")); code != http.StatusUnauthorized || answer["setUpAuthenticator"] != nil || session != "" {
		t.Errorf("signing in without a code: %d %v", code, answer)
	}
	// Somebody with the password must not get to replace the app, or learn that
	// the password is right.
	if code, a, _ := webCall(t, s, "/api/authenticator", "", signInAs("anna", "")); code != http.StatusUnauthorized || a["error"] != answer["error"] {
		t.Errorf("a second key: %d %v", code, a)
	}
}

func TestTheRuleReachesExistingUsersAtOnce(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	s.change(t, store.Change{AddUser: &store.User{
		ID: "carl", Name: "C", Email: "carl@example.com", Phone: "1", Handle: "carl", TOTPSecret: []byte("x"),
		Grants: []store.Grant{{Scope: store.ScopeCluster, Right: store.RightClusterManager}},
	}})
	carl, old := testSession(t, s, "carl"), testSession(t, s, "anna")
	anna := dialDispatcher(t, s, "anna")
	eventually(t, "the page recommends the app", func() bool {
		anna.mu.Lock()
		defer anna.mu.Unlock()
		return anna.state.NoAuthenticator
	})
	access := map[string]any{
		"user": "anna", "rha68Handle": "R-anna", "networks": []string{"RHA68"}, "role": "operator", "scope": "cluster",
	}
	if code, a, _ := webCall(t, s, "/api/admin/users/access", carl, access); code != http.StatusOK {
		t.Fatalf("without the rule: %d %v", code, a)
	}
	if len(s.sessions.List()) != 3 {
		t.Error("a change without the rule ended a sign-in")
	}
	access["requireAuthenticator"] = true
	if code, a, _ := webCall(t, s, "/api/admin/users/access", carl, access); code != http.StatusOK {
		t.Fatalf("with the rule: %d %v", code, a)
	}
	eventually(t, "the live connection ends", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.browsers) == 0
	})
	_, key, _ := webCall(t, s, "/api/authenticator", "", signInAs("anna", ""))
	if code, a, _ := webCall(t, s, "/api/authenticator", "", signInAs("anna", scan(t, key))); code != http.StatusOK {
		t.Fatalf("setting up the app: %d %v", code, a)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: old}) //nolint:gosec // a request has no cookie settings
	if _, _, ok := s.signedIn(r); ok {
		t.Error("the sign-in from before the rule works again")
	}
}

func TestChoosingTheAppKeepsTheConnection(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	anna := dialDispatcher(t, s, "anna")
	own := testSession(t, s, "anna")
	sessions := len(s.sessions.List())
	_, key, _ := webCall(t, s, "/api/authenticator", own, signInAs("anna", ""))
	code, a, session := webCall(t, s, "/api/authenticator", own, signInAs("anna", scan(t, key)))
	if code != http.StatusOK || session != "" || len(s.sessions.List()) != sessions {
		t.Fatalf("setting up the app while signed in: %d %v", code, a)
	}
	eventually(t, "the page stops recommending it", func() bool {
		anna.mu.Lock()
		defer anna.mu.Unlock()
		return !anna.state.NoAuthenticator
	})
}

func TestAKeyIsOnlyValidForAWhile(t *testing.T) {
	var a authenticatorSetups
	now := time.Now()
	first := a.start("anna", now)
	second := a.start("anna", now)
	if got, ok := a.get("anna", now.Add(authenticatorSetupLife-time.Second)); !ok || string(got) != string(second) || string(got) == string(first) {
		t.Error("the newest key does not work")
	}
	if _, ok := a.get("anna", now.Add(authenticatorSetupLife)); ok {
		t.Error("an old key still works")
	}
	if _, ok := a.get("boris", now); ok {
		t.Error("another user has a key")
	}
}

func TestANewInvitationResetsTheApp(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	s.change(t, store.Change{SetAuthenticator: &store.Authenticator{User: "anna", Secret: []byte("lost with the phone")}})
	token := auth.RandomToken(32)
	s.change(t, store.Change{Reinvite: &store.Invite{User: "anna", TokenHash: auth.Hash(token), Expires: time.Now().Add(time.Hour)}})
	invite := map[string]any{"token": base64.RawURLEncoding.EncodeToString(token), "password": testPassword}
	if code, a, _ := webCall(t, s, "/api/invite", "", invite); code != http.StatusOK || a["mustUseAuthenticator"] != false {
		t.Fatalf("using the invitation: %d %v", code, a)
	}
	if code, a, _ := webCall(t, s, "/api/login", "", signInAs("anna", "")); code != http.StatusOK {
		t.Errorf("signing in without the lost phone: %d %v", code, a)
	}
}
