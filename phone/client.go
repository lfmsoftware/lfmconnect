// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package phone is the shared core of the phone apps: it signs in to a control
// node, keeps the live connection, and handles the talk rules and the audio.
//
// It follows docs/client-interface.md. gomobile turns it into a library for
// Android (and later iOS), so the exported names use only types that gomobile
// supports. The app around it supplies the screen, the microphone and the
// loudspeaker.
package phone

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/lang"
)

// Link states, reported by Listener.LinkChanged.
const (
	LinkOffline = iota
	LinkConnecting
	LinkConnected
	// LinkProblem means that the control node has stopped answering. Talking
	// is not possible.
	LinkProblem
)

const (
	sessionCookie = "__Host-lfmconnect"
	requestTime   = 15 * time.Second
	minBackoff    = time.Second
	maxBackoff    = 15 * time.Second
)

// Listener is told what happens. Its methods are called from background
// threads, must return quickly and must not call the Client.
type Listener interface {
	LinkChanged(link int)
	// StateChanged delivers the "state" object of the client interface.
	StateChanged(json string)
	// TalkPermitted means that the user is now talking.
	TalkPermitted()
	// TalkRefused and TalkCut mean that the user must release the button and
	// press again.
	TalkRefused(reason string)
	TalkCut()
	// Refused reports that a request other than talking was refused.
	Refused(reason string)
	// SessionChanged delivers a new value of Session, which the app must keep
	// in place of the old one.
	SessionChanged(session string)
	// SignedOut means that the session has ended and the client has stopped.
	SignedOut()
}

// Client is a connection to one cluster.
type Client struct {
	base     string
	http     *http.Client
	listener Listener
	mix      *mixer

	mu        sync.Mutex
	signIn    roaming
	away      string          // the address in use, when it is not base
	failures  int             // to reach the control node in use, in a row
	refused   int             // how many other control nodes in a row refused the pass
	trusted   map[string]bool // SHA-256 of the certificates accepted by the user
	untrusted string          // SHA-256 of the certificate that was last refused
	stop      context.CancelFunc
	stopped   chan struct{}
	live      *session
	place     string
	expires   int64
	language  lang.Language
}

// NewClient prepares a client. address is the control node's web address, with or
// without https:// in front.
func NewClient(address string, listener Listener) (*Client, error) {
	base, err := webAddress(address)
	if err != nil {
		return nil, err
	}
	c := &Client{base: base, listener: listener, mix: newMixer()}
	c.http = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				// VerifyConnection does the full check instead, except for
				// one certificate that the user has accepted.
				InsecureSkipVerify: true, //nolint:gosec // see above
				VerifyConnection:   c.verify,
			},
			TLSHandshakeTimeout: 10 * time.Second,
		},
		// The session cookie must never follow a redirect elsewhere.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return c, nil
}

func webAddress(address string) (string, error) {
	errBad := errors.New("this is not a valid address. It looks like radio.example.com")
	a := strings.TrimSpace(address)
	if !strings.Contains(a, "://") {
		a = "https://" + a
	}
	u, err := url.Parse(a)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(u.Host, " \t") {
		return "", errBad
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", errors.New("the address must start with https://")
	}
	return "https://" + strings.ToLower(u.Host), nil
}

// Address returns the control node's web address in full.
func (c *Client) Address() string { return c.base }

func (c *Client) verify(cs tls.ConnectionState) error {
	leaf := cs.PeerCertificates[0]
	sum := sha256.Sum256(leaf.Raw)
	fingerprint := hex.EncodeToString(sum[:])
	c.mu.Lock()
	trusted := c.trusted[fingerprint]
	c.mu.Unlock()
	if trusted {
		return nil
	}
	opts := verifyOptions(cs)
	_, err := leaf.Verify(opts)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.untrusted = ""
	if err != nil {
		c.untrusted = fingerprint
	}
	return err
}

// UntrustedCertificate returns the SHA-256 fingerprint of the certificate that
// made the last request fail, or "".
func (c *Client) UntrustedCertificate() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.untrusted
}

// TrustCertificate accepts a certificate that the system does not trust. It is
// meant for test builds only.
func (c *Client) TrustCertificate(fingerprint string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.trusted == nil {
		c.trusted = map[string]bool{}
	}
	c.trusted[strings.ToLower(fingerprint)] = true
}

// Session returns the secret of the current sign-in, so that the app can keep
// it, or "" when signed out. It also has what is needed to go on to another
// control node of the cluster.
func (c *Client) Session() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.signIn.String()
}

// SetSession continues an earlier sign-in.
func (c *Client) SetSession(session string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.signIn, c.away, c.failures, c.refused = readRoaming(session), "", 0, 0
}

// Login signs in. code is the one-time code, or empty for a user without one.
// device names this phone in the list of sign-ins that managers see. The error
// text can be shown to the user.
func (c *Client) Login(name, password, code, device string) error {
	var answer struct {
		Expires time.Time `json:"expires"`
	}
	cookies, err := c.post("/api/login", map[string]any{
		"name": name, "password": password, "code": code, "device": device, "phone": true,
	}, &answer)
	if err != nil {
		return err
	}
	for _, k := range cookies {
		if k.Name == sessionCookie && k.Value != "" {
			c.mu.Lock()
			c.signIn, c.away, c.expires = roaming{Token: k.Value}, "", answer.Expires.Unix()
			c.mu.Unlock()
			return nil
		}
	}
	return c.notLFM()
}

// SessionExpires returns when the sign-in made by Login ends, in seconds since
// 1970.
func (c *Client) SessionExpires() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.expires
}

// Logout stops the connection and ends the sign-in, also on the control nodes if
// one can be reached.
func (c *Client) Logout() error {
	c.Stop()
	if c.at() != c.base {
		if err := c.signOutAway(); err == nil {
			c.SetSession("")
			return nil
		}
	}
	_, err := c.post("/api/logout", struct{}{}, &struct{}{})
	c.SetSession("")
	return err
}

// post reads the answer into out and returns the cookies that came with it.
func (c *Client) post(path string, body, out any) ([]*http.Cookie, error) {
	cookies, _, err := c.call(c.base, path, requestTime, body, out)
	return cookies, err
}

// call sends a request to one control node. status is 0 if there was no answer.
func (c *Client) call(base, path string, limit time.Duration, body, out any) (cookies []*http.Cookie, status int, err error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	req.Header = c.header(base)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		slog.Info("request failed", "path", path, "error", err)
		if c.UntrustedCertificate() != "" {
			return nil, 0, errors.New(c.text("the control node's certificate is not trusted. Check the address"))
		}
		return nil, 0, errors.New(c.text("the control node cannot be reached. Check the address and your connection"))
	}
	defer func() { _ = res.Body.Close() }()
	answer := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 64<<10))
	if res.StatusCode == http.StatusOK {
		if err := answer.Decode(out); err != nil {
			return nil, res.StatusCode, c.notLFM()
		}
		return res.Cookies(), res.StatusCode, nil
	}
	var fail struct {
		Error string `json:"error"`
	}
	_ = answer.Decode(&fail) // no text means the default below
	if fail.Error == "" {
		return nil, res.StatusCode, c.notLFM()
	}
	return nil, res.StatusCode, errors.New(c.text(fail.Error))
}

// SetLanguage chooses the language of the messages that the user sees: "fi" for
// Finnish, or "en". It must be set before signing in. While connected, it also
// tells the control node.
func (c *Client) SetLanguage(language string) {
	c.mu.Lock()
	c.language = lang.Choose(language)
	s := c.live
	c.mu.Unlock()
	if s != nil {
		s.send(message{Language: language})
	}
}

// Translate gives a message in a language, for an error that comes before there
// is a Client.
func Translate(language, message string) string { return lang.Choose(language).Text(message) }

// text translates a message for the user. A new control node has translated its
// messages already, and those stay as they are.
func (c *Client) text(message string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.language.Text(message)
}

func (c *Client) notLFM() error {
	return errors.New(c.text("this address did not answer like an LFMconnect control node"))
}

func (c *Client) header(base string) http.Header {
	h := http.Header{}
	c.mu.Lock()
	if c.language != "" {
		h.Set("Accept-Language", string(c.language))
	}
	c.mu.Unlock()
	if t := c.secret(base); t != "" {
		h.Set("Cookie", sessionCookie+"="+t)
	}
	return h
}

// Start connects, and connects again whenever the connection is lost, until
// Stop is called or the sign-in ends.
func (c *Client) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stop != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.stop, c.stopped = cancel, make(chan struct{})
	go c.run(ctx, c.stopped)
}

// Stop ends talking and disconnects. It returns when both are done.
func (c *Client) Stop() {
	c.mu.Lock()
	stop, stopped := c.stop, c.stopped
	c.mu.Unlock()
	if stop == nil {
		return
	}
	stop()
	<-stopped
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped == stopped {
		c.stop = nil
	}
}

func (c *Client) run(ctx context.Context, stopped chan struct{}) {
	defer close(stopped)
	backoff := minBackoff
	for {
		c.listener.LinkChanged(LinkConnecting)
		started := time.Now()
		err := c.connect(ctx)
		c.mix.reset()
		if ctx.Err() == nil && errors.Is(err, errSignedOut) {
			c.mu.Lock()
			c.signIn, c.stop = roaming{}, nil
			c.mu.Unlock()
			c.listener.LinkChanged(LinkOffline)
			c.listener.SignedOut()
			return
		}
		c.listener.LinkChanged(LinkOffline)
		if ctx.Err() != nil {
			return
		}
		slog.Info("not connected", "error", err)
		if errors.Is(err, errRefused) {
			c.passRefused()
		}
		if c.moveOn() || time.Since(started) > time.Minute {
			backoff = minBackoff
		}
		select {
		case <-ctx.Done():
			return
		// A random part keeps many phones from reconnecting at once.
		case <-time.After(backoff + rand.N(backoff)): //nolint:gosec // not a secret
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (c *Client) current() *session {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.live
}

// Press asks to talk in a talkgroup. While the button is held, the app must call
// Hold at least every 200 ms from the thread that watches the button.
func (c *Client) Press(talkgroup string) {
	if s := c.current(); s != nil {
		s.press(talkgroup)
		return
	}
	c.listener.TalkRefused(c.text("not connected"))
}

// Hold confirms that the button is still held. Talking ends if the calls stop,
// so a frozen screen cannot leave a transmitter on.
func (c *Client) Hold() {
	if s := c.current(); s != nil {
		s.hold()
	}
}

// Release ends talking.
func (c *Client) Release() {
	if s := c.current(); s != nil {
		s.release()
	}
}

// SetChannel changes a radio's channel, counted from 1.
func (c *Client) SetChannel(radio string, channel int) {
	if s := c.current(); s != nil {
		s.send(message{Channel: &channelRequest{radio, channel}})
	}
}

// SetPlace sets this terminal's location or role, which the user types and other
// dispatchers see. Empty text clears it.
func (c *Client) SetPlace(text string) {
	c.mu.Lock()
	c.place = text
	s := c.live
	c.mu.Unlock()
	if s != nil {
		s.send(message{Place: &text})
	}
}

// WriteMic takes 20 ms from the microphone: 960 samples of 16-bit little-endian
// mono at 48 kHz. It returns false when no more is wanted, and the app must then
// close the microphone.
func (c *Client) WriteMic(pcm []byte) bool {
	s := c.current()
	return s != nil && s.writeMic(pcm)
}

// WaitAudio waits until there is something to play, and returns false if there
// was nothing within the given time.
func (c *Client) WaitAudio(milliseconds int) bool {
	return c.mix.wait(time.Duration(milliseconds) * time.Millisecond)
}

// ReadAudio returns the next 20 ms for the loudspeaker, in the same format as
// WriteMic, or nothing when it has become quiet. The app must call it as fast as
// the loudspeaker plays.
func (c *Client) ReadAudio() []byte { return c.mix.read() }

// SetVolume sets a talkgroup's volume from 0 to 100. At 0, its calls do not
// start the loudspeaker.
func (c *Client) SetVolume(talkgroup string, percent int) { c.mix.setVolume(talkgroup, percent) }
