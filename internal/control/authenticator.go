// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"bytes"
	"encoding/base32"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
	"github.com/lfmsoftware/lfmconnect/internal/store"
)

// authenticatorSetupLife is how long a new QR code can be confirmed.
const authenticatorSetupLife = 30 * time.Minute

// authenticatorSetups holds the secrets that users have been shown but not yet
// confirmed with a code. Only somebody with the password can add one, and each
// user has at most one.
type authenticatorSetups struct {
	mu sync.Mutex
	m  map[string]authenticatorSetup
}

type authenticatorSetup struct {
	secret []byte
	until  time.Time
}

// start makes a new secret, which replaces an earlier one.
func (a *authenticatorSetups) start(user string, now time.Time) []byte {
	secret := auth.RandomToken(20)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.m == nil {
		a.m = map[string]authenticatorSetup{}
	}
	a.m[user] = authenticatorSetup{secret, now.Add(authenticatorSetupLife)}
	return secret
}

func (a *authenticatorSetups) get(user string, now time.Time) ([]byte, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.m[user]
	return x.secret, ok && now.Before(x.until)
}

func (a *authenticatorSetups) end(user string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.m, user)
}

// forAuthenticator is what a page shows to connect an authenticator app.
func forAuthenticator(cluster, handle string, secret []byte) map[string]string {
	return map[string]string{
		"qr":     qrImage(auth.TOTPURL(cluster, handle, secret)),
		"secret": base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret),
	}
}

// setUpAuthenticator connects an authenticator app to a user who has none. It
// always needs the password, so that an unattended page cannot be used for it.
// Without a code it answers with a new secret. With a code from the app, it
// saves the secret and signs the user in.
func (s *Server) setUpAuthenticator(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Code     string `json:"code"`
		Device   string `json:"device"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	u, ok := s.checkPassword(w, r, req.Name, req.Password, func(u store.User, _ string, _ time.Time) (bool, string) {
		// The answer must not tell that the password is right.
		return len(u.TOTPSecret) == 0, ": right password, but the authenticator app is already set up"
	})
	if !ok {
		return
	}
	now := time.Now()
	if req.Code == "" {
		writeJSON(w, forAuthenticator(s.store.State().Cluster.Name, u.Handle, s.setups.start(u.ID, now)))
		return
	}
	secret, ok := s.setups.get(u.ID, now)
	if !ok {
		fail(w, http.StatusConflict, "This QR code is too old. Start again to get a new one.")
		return
	}
	if !s.totp.Check(u.ID, secret, req.Code, now) {
		fail(w, http.StatusBadRequest, "The one-time code is wrong. Check the time on your phone, wait for a new code and try again.")
		return
	}
	err := s.store.Commit(u.ID, store.Change{SetAuthenticator: &store.Authenticator{User: u.ID, Secret: secret}},
		func(st *store.State) error {
			// The password may have been reset since it was checked.
			if x := st.Users[u.ID]; x.Disabled || x.PasswordHash != u.PasswordHash {
				return errors.New("your account has just been changed. Sign in again")
			}
			if latest, ok := s.setups.get(u.ID, now); !ok || !bytes.Equal(latest, secret) {
				return errors.New("a newer QR code has been made. Start again")
			}
			return nil
		})
	if err != nil {
		fail(w, http.StatusConflict, sentence(err))
		return
	}
	s.setups.end(u.ID)
	s.audit(u.ID, "set up an authenticator app", "from "+s.clientIP(r))
	if now, _, ok := s.signedIn(r); ok && now.ID == u.ID {
		writeJSON(w, struct{}{}) // keeps the sign-in, and its live connection
		return
	}
	s.startSession(w, r, u, req.Device, false, false)
}
