// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package phone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// The control node tells all control nodes of the cluster. When the one in use
// is gone, the client goes on to the next one with the pass that it got, and
// comes back to the first one when the others fail too. It uses one at a time.

const (
	triesBeforeMoving = 2
	// dialTime is how long to wait for a control node when there are others.
	dialTime = 6 * time.Second
)

// roaming is what the client knows about the cluster's control nodes. The app
// keeps it with the sign-in, so that it works also after a restart.
type roaming struct {
	Token string `json:"token"`
	Pass  string `json:"pass,omitempty"`
	// Home is the name of the control node where the user signed in. Its
	// address is the one that the user gave.
	Home  string        `json:"home,omitempty"`
	Nodes []controlNode `json:"nodes,omitempty"`
}

type controlNode struct {
	Name string `json:"name"`
	Web  string `json:"web"`
	Self bool   `json:"self,omitempty"`
}

func (r roaming) String() string {
	if len(r.Nodes) == 0 || r.Token == "" {
		return r.Token
	}
	b, err := json.Marshal(r) //nolint:gosec // the app keeps it encrypted
	if err != nil {
		panic(err) // plain strings always marshal
	}
	return string(b)
}

func readRoaming(text string) roaming {
	var r roaming
	if json.Unmarshal([]byte(text), &r) != nil || r.Token == "" {
		return roaming{Token: text}
	}
	return r
}

// at returns the address of the control node in use.
func (c *Client) at() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.away != "" {
		return c.away
	}
	return c.base
}

// others are the addresses of the control nodes after the first one. The lock
// must be held.
func (c *Client) others() []string {
	var list []string
	for _, n := range c.signIn.Nodes {
		if web, err := webAddress(n.Web); err == nil && n.Name != c.signIn.Home && web != c.base {
			list = append(list, web)
		}
	}
	return list
}

// heardNodes takes a new list into use. The app must keep a change.
func (c *Client) heardNodes(list []controlNode) {
	c.mu.Lock()
	home := c.signIn.Home
	for i, n := range list {
		if n.Self && c.away == "" {
			home = n.Name
		}
		list[i].Self = false
	}
	changed := home != c.signIn.Home || !slices.Equal(list, c.signIn.Nodes)
	c.signIn.Home, c.signIn.Nodes = home, list
	if len(list) == 0 {
		c.signIn.Pass = ""
	}
	c.mu.Unlock()
	if changed {
		c.listener.SessionChanged(c.Session())
	}
}

func (c *Client) heardPass(pass string) {
	c.mu.Lock()
	c.signIn.Pass, c.refused = pass, 0
	c.mu.Unlock()
	c.listener.SessionChanged(c.Session())
}

// moveOn notes that the control node in use did not answer, and reports whether
// the client now goes to another one than the first.
func (c *Client) moveOn() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failures++
	others := c.others()
	if c.failures < triesBeforeMoving || c.away == "" && (c.signIn.Pass == "" || len(others) == 0) {
		return false
	}
	c.failures = 0
	next := 0 // from the first one, or from one that is no longer there
	if c.away != "" {
		next = slices.Index(others, c.away) + 1
	}
	c.away = ""
	if next < len(others) && c.signIn.Pass != "" {
		c.away = others[next]
	}
	return c.away != ""
}

func (c *Client) reached() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failures, c.refused = 0, 0
}

var errRefused = errors.New("the other control node did not accept the sign-in")

// ticket continues the sign-in on the control node in use, which is not the
// first one, and returns the address for one connection.
func (c *Client) ticket() (string, error) {
	c.mu.Lock()
	pass := c.signIn.Pass
	c.mu.Unlock()
	var answer struct {
		Ticket string `json:"ticket"`
	}
	_, status, err := c.call(c.at(), "/api/pass", dialTime, map[string]string{"pass": pass}, &answer)
	if status == http.StatusUnauthorized {
		return "", errRefused
	}
	if err != nil {
		return "", err
	}
	return "/ws?ticket=" + url.QueryEscape(answer.Ticket), nil
}

// passRefused gives the pass up once all other control nodes have refused it.
// The sign-in may still be good on the first one, for example when the phone
// was off for days, so only that one can end it.
func (c *Client) passRefused() {
	c.mu.Lock()
	c.failures = triesBeforeMoving // the next one at once
	c.refused++
	over := c.refused >= len(c.others())
	if over {
		c.signIn.Pass, c.refused = "", 0
	}
	c.mu.Unlock()
	if over {
		c.listener.SessionChanged(c.Session())
		c.listener.Refused(c.text("the other control nodes ask you to sign in again"))
	}
}

// signOutAway ends the sign-in through a control node that is not the first one.
func (c *Client) signOutAway() error {
	path, err := c.ticket()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), dialTime)
	defer cancel()
	conn, res, err := websocket.Dial(ctx, c.at()+path, &websocket.DialOptions{HTTPClient: c.http})
	if res != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxMessage)
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"signOut":true}`)); err != nil {
		return err
	}
	for { // the control node closes the connection when it is done
		if _, _, err := conn.Read(ctx); err != nil {
			return ctx.Err()
		}
	}
}

// secret returns the cookie for an address. Only the first control node gets it.
func (c *Client) secret(base string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !strings.EqualFold(base, c.base) {
		return ""
	}
	return c.signIn.Token
}
