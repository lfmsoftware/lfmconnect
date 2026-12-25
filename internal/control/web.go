// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/lang"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

//go:embed web
var webFiles embed.FS

// The __Host- prefix makes browsers refuse the cookie unless it is secure and
// belongs to exactly this host.
const sessionCookie = "__Host-lfmconnect"

// apiVersion changes when an existing client would stop working. The client
// interface is described in docs/client-interface.md.
const apiVersion = 1

func (s *Server) webHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", staticFiles("index.html"))
	mux.HandleFunc("GET /ws", s.serveBrowser)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	mux.HandleFunc("GET /api/session", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{"signedIn": false, "api": apiVersion}
		if u, sess, ok := s.signedIn(r); ok {
			out["signedIn"], out["expires"] = true, s.expires(u, sess)
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("POST /api/invite", s.acceptInvite)
	mux.HandleFunc("POST /api/authenticator", s.setUpAuthenticator)
	mux.HandleFunc("POST /api/passkey/options", s.passkeyOptions)
	mux.HandleFunc("POST /api/passkey/login", s.passkeyLogin)
	s.adminRoutes(mux)
	// Pages of the other control nodes may ask these, see pass.go.
	all := http.NewServeMux()
	all.HandleFunc("POST /api/pass", s.usePass)
	all.HandleFunc("OPTIONS /api/pass", s.usePass)
	all.Handle("/", http.NewCrossOriginProtection().Handler(mux))
	return s.secureHeaders(all)
}

// staticFiles serves the embedded pages, with one of them as the front page.
func staticFiles(front string) http.Handler {
	files, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err) // the folder is compiled in
	}
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if strings.HasSuffix(r.URL.Path, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json") // Go does not know this type
		}
		if r.URL.Path == "/" {
			http.ServeFileFS(w, r, files, front)
			return
		}
		server.ServeHTTP(w, r)
	})
}

func (s *Server) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		connect := "'self'"
		for _, n := range s.otherMembers() {
			connect += " " + n.Web + " wss://" + strings.TrimPrefix(n.Web, "https://")
		}
		h.Set("Content-Security-Policy", "default-src 'self'; connect-src "+connect+"; img-src 'self' data:; object-src 'none'; "+
			"base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "microphone=(self), camera=(), geolocation=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if r.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Content-Language", string(lang.Choose(r.Header.Get("Accept-Language"))))
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v) // fails only when the client is gone
}

// answerLanguage returns the language that secureHeaders chose for the answer.
func answerLanguage(w http.ResponseWriter) lang.Language {
	return lang.Language(w.Header().Get("Content-Language"))
}

// fail sends an error message that the page shows to the user, in the user's
// language. The message itself is in English.
func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": answerLanguage(w).Text(message)})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "The request could not be read.")
		return false
	}
	return true
}

func qrImage(text string) string {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "" // too long for a QR code; the text is always shown too
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG())
}

// clientIP returns the client's address. It believes X-Forwarded-For only from
// a trusted proxy, and only the part that the proxies themselves added.
func (s *Server) clientIP(r *http.Request) string {
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip := ap.Addr().Unmap()
	trusted := func(a netip.Addr) bool {
		return slices.ContainsFunc(s.cfg.TrustedProxies, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0 && trusted(ip); i-- {
		next, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		ip = next.Unmap()
	}
	return ip.String()
}

// signedIn returns the user of a request.
func (s *Server) signedIn(r *http.Request) (store.User, auth.Session, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return store.User{}, auth.Session{}, false
	}
	sess, ok := s.sessions.Get(c.Value)
	if !ok {
		return store.User{}, auth.Session{}, false
	}
	u, ok := s.accepts(sess)
	return u, sess, ok
}

// accepts reports whether a sign-in still works, and returns its user.
func (s *Server) accepts(sess auth.Session) (store.User, bool) {
	st := s.store.State()
	u, ok := st.Users[sess.User]
	return u, ok && !u.Disabled && !u.LacksAuthenticator() && time.Now().Before(s.expires(u, sess)) &&
		(sess.Password == "" || sess.Password == auth.PasswordMark(u.PasswordHash)) && !s.removed(st)
}

func (s *Server) expires(u store.User, sess auth.Session) time.Time {
	return sess.Expires(s.store.State().Manager(u.ID))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Code     string `json:"code"`
		Device   string `json:"device"`
		Phone    bool   `json:"phone"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	u, ok := s.checkPassword(w, r, req.Name, req.Password, func(u store.User, network string, now time.Time) (bool, string) {
		if len(u.TOTPSecret) == 0 {
			return true, ""
		}
		return s.checkCode(u, req.Code, network, now)
	})
	if !ok {
		return
	}
	if u.LacksAuthenticator() {
		s.audit(u.ID, "sign-in stopped", "authenticator app not set up, from "+s.clientIP(r))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": answerLanguage(w).Text(
				"You must use an authenticator app. Sign in on the web page of your cluster to set it up."),
			"setUpAuthenticator": true,
		})
		return
	}
	s.startSession(w, r, u, req.Device, req.Phone, false)
}

// checkPassword checks a name and password, and then what second checks. It
// slows down guessing, and answers the client itself when something is wrong.
// second also tells the audit log why it failed.
func (s *Server) checkPassword(w http.ResponseWriter, r *http.Request, typed, password string,
	second func(u store.User, network string, now time.Time) (ok bool, why string),
) (store.User, bool) {
	now := time.Now()
	ip := s.clientIP(r)
	network := networkOf(ip)
	places := s.signInPlaces
	if s.knownUser(network) {
		places = s.knownPlaces
	}
	select {
	case places <- struct{}{}:
		defer func() { <-places }()
	default:
		fail(w, http.StatusServiceUnavailable, "Too many people are signing in right now. Try again in a moment.")
		return store.User{}, false
	}
	name := cleanLine(typed, maxSignInName)
	keys := []string{"login|" + network + "|" + strings.ToLower(name), "login|" + network}
	if !s.limiter.Try(now, keys...) {
		fail(w, http.StatusTooManyRequests, "Too many tries. Wait a while and try again.")
		return store.User{}, false
	}
	u, found := s.store.State().FindUser(typed)
	ok := auth.CheckPassword(password, u.PasswordHash) && found && !u.Disabled
	why := ""
	if ok {
		ok, why = second(u, network, now)
	}
	if !ok {
		s.audit(nobody, "sign-in failed", name+" from "+ip+why)
		fail(w, http.StatusUnauthorized, "The name, password or one-time code is wrong. If you use an authenticator app, wait for a new code.")
		return store.User{}, false
	}
	s.limiter.Succeeded(keys...)
	return u, true
}

// nobody is the audit log's name for somebody who has not signed in.
const nobody = "unknown"

// webDevice is the name of a device that has not told its own.
const webDevice = "Web browser"

// startSession signs a user in after every check.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u store.User, device string, phone, strong bool) {
	ip := s.clientIP(r)
	device = cleanText(device)
	if device == "" {
		device = webDevice
	}
	token, sess, err := s.sessions.Create(auth.Session{
		User: u.ID, Device: device, Network: networkOf(ip), Phone: phone, Strong: strong,
		Password: auth.PasswordMark(s.store.State().Users[u.ID].PasswordHash),
	})
	if err != nil {
		s.log.Error("could not save a sign-in", "error", err)
		fail(w, http.StatusInternalServerError, "The sign-in could not be saved.")
		return
	}
	expires := s.expires(u, sess)
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/",
		MaxAge: int(time.Until(expires).Seconds()),
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	s.audit(u.ID, "signed in", device+" from "+ip)
	writeJSON(w, map[string]any{"expires": expires})
}

// checkCode checks a one-time code after the right password, and tells the audit
// log why it failed. Wrong codes are also counted for the user, whatever network
// they come from. Only somebody with the password can fill that count, and it
// does not apply where the user has signed in before, so it cannot keep the real
// user out there. The answer to the client never tells that the password is right.
func (s *Server) checkCode(u store.User, code, network string, now time.Time) (ok bool, why string) {
	key := "code|" + u.ID
	if !s.sessions.Known(network, u.ID) && !s.limiter.Try(now, key) {
		return false, ": right password, but too many wrong one-time codes"
	}
	if !s.totp.Check(u.ID, u.TOTPSecret, code, now) {
		return false, ": right password, wrong one-time code"
	}
	s.limiter.Succeeded(key)
	return true, ""
}

// endSession ends a sign-in and drops its live connections, which also ends a
// transmission.
func (s *Server) endSession(id string) (bool, error) {
	var err error
	if len(s.store.State().ControlNodes) > 0 {
		now := time.Now()
		err = s.store.EndSession(id, now)
		s.tellEnded(id, now)
	}
	found, dropErr := s.dropSession(id)
	return found, errors.Join(err, dropErr)
}

// dropSession is the part of endSession on this control node.
func (s *Server) dropSession(id string) (bool, error) {
	found, err := s.sessions.End(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	for b := range s.browsers {
		if b.session == id {
			b.cancel(errSessionEnded)
		}
	}
	return found, err
}

var errSessionEnded = errors.New("the sign-in was ended")

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if sess, ok := s.sessions.Get(c.Value); ok {
			if _, err := s.endSession(sess.ID); err != nil {
				s.log.Error("could not delete a sign-in", "error", err)
			}
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, struct{}{})
}

func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	token, err := base64.RawURLEncoding.DecodeString(req.Token)
	if err != nil {
		fail(w, http.StatusBadRequest, "This invitation link is damaged.")
		return
	}
	hash := auth.Hash(token)
	user := ""
	for _, u := range s.store.State().Users {
		if len(u.InviteHash) > 0 && string(u.InviteHash) == string(hash) {
			user = u.ID
		}
	}
	if user == "" {
		fail(w, http.StatusForbidden, sentence(errBadInvite))
		return
	}
	pw, err := auth.HashPassword(req.Password)
	if err != nil {
		fail(w, http.StatusBadRequest, sentence(err))
		return
	}
	err = s.store.Commit(user, store.Change{AcceptInvite: &store.Accept{User: user, PasswordHash: pw}},
		func(st *store.State) error {
			u := st.Users[user]
			if u.Disabled || string(u.InviteHash) != string(hash) || time.Now().After(u.InviteExpires) {
				return errBadInvite
			}
			return nil
		})
	if err != nil {
		fail(w, http.StatusForbidden, sentence(err))
		return
	}
	// The page goes on to the authenticator app with these.
	u := s.store.State().Users[user]
	writeJSON(w, map[string]any{"handle": u.Handle, "mustUseAuthenticator": u.MustUseAuthenticator()})
}

var errBadInvite = errors.New("this invitation has been used or has expired. Ask for a new one")

// sentence turns an error into text for the page.
func sentence(err error) string {
	t := err.Error()
	return strings.ToUpper(t[:1]) + t[1:] + "."
}
