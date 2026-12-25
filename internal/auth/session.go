// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package auth

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// How long a sign-in lasts.
const (
	SessionLife      = 12 * time.Hour
	PhoneSessionLife = 30 * 24 * time.Hour
)

// Session is one signed-in browser or phone.
type Session struct {
	// ID names the session in lists. It is not secret and gives no access.
	ID      string    `json:"id"`
	User    string    `json:"user"`
	Device  string    `json:"device"`
	Phone   bool      `json:"phone,omitempty"`
	Created time.Time `json:"created"`
	// Network is where the user signed in. Older sessions have none.
	Network string `json:"network,omitempty"`
	// Strong is set when the user signed in with a passkey, on this control
	// node.
	Strong bool `json:"strong,omitempty"`
	// Password tells which password the user had, see PasswordMark. Older
	// sessions have none.
	Password string `json:"password,omitempty"`
	// Moved is set when the sign-in was made on another control node.
	Moved bool `json:"moved,omitempty"`
}

// PasswordMark is a short name for a password hash. A sign-in ends when the
// user's password is no longer the one with this mark.
func PasswordMark(passwordHash string) string {
	return hex.EncodeToString(Hash([]byte("mark\x00" + passwordHash))[:8])
}

// Expires says when the session ends. Only the phones of users without
// management rights stay signed in for long.
func (s Session) Expires(manager bool) time.Time {
	if s.Phone && !manager {
		return s.Created.Add(PhoneSessionLife)
	}
	return s.Created.Add(SessionLife)
}

// SessionDisk keeps sessions through a restart.
type SessionDisk interface {
	LoadSessions() (map[string][]byte, error)
	SaveSession(key string, data []byte) error
	DeleteSessions(keys []string) error
}

// Sessions holds all sessions. Only hashes of the secret tokens are kept.
type Sessions struct {
	disk SessionDisk
	mu   sync.Mutex
	m    map[string]Session
}

// NewSessions reads the saved sessions.
func NewSessions(disk SessionDisk) (*Sessions, error) {
	saved, err := disk.LoadSessions()
	if err != nil {
		return nil, err
	}
	s := &Sessions{disk: disk, m: map[string]Session{}}
	for k, b := range saved {
		var v Session
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, fmt.Errorf("a saved sign-in is damaged: %w", err)
		}
		s.m[k] = v
	}
	return s, nil
}

// Create starts a session and returns its secret token. It fills in the ID and
// the time of v.
func (s *Sessions) Create(v Session) (string, Session, error) {
	token := RandomToken(32)
	v.ID, v.Created = hex.EncodeToString(RandomToken(8)), time.Now().UTC()
	if _, err := s.end(func(old Session) bool { return time.Since(old.Created) > PhoneSessionLife }); err != nil {
		return "", Session{}, err
	}
	if err := s.save(string(Hash(token)), v); err != nil {
		return "", Session{}, err
	}
	return base64.RawURLEncoding.EncodeToString(token), v, nil
}

func (s *Sessions) save(key string, v Session) error {
	b, err := json.Marshal(v) //nolint:gosec // Password is only a mark
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.disk.SaveSession(key, b); err != nil {
		return err
	}
	s.m[key] = v
	return nil
}

// Adopt continues a session that was made on another control node. It has no
// token here, and an earlier one with the same ID stays as it is.
func (s *Sessions) Adopt(v Session) error {
	if s.Active(v.ID) {
		return nil
	}
	v.Strong, v.Moved = false, true
	return s.save("moved:"+v.ID, v)
}

// Get finds the session that a token belongs to. The caller checks Expires.
func (s *Sessions) Get(token string) (Session, bool) {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return Session{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[string(Hash(b))]
	return v, ok
}

// List returns all sessions, in no particular order.
func (s *Sessions) List() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]Session, 0, len(s.m))
	for _, v := range s.m {
		list = append(list, v)
	}
	return list
}

// Active reports whether a session still exists.
func (s *Sessions) Active(id string) bool {
	_, ok := s.Find(id)
	return ok
}

// Find returns the session with an ID.
func (s *Sessions) Find(id string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.m {
		if v.ID == id {
			return v, true
		}
	}
	return Session{}, false
}

// Known reports whether a user has signed in from a network and not signed out
// again. An empty user means any user.
func (s *Sessions) Known(network, user string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.m {
		if v.Network == network && network != "" && (user == "" || v.User == user) {
			return true
		}
	}
	return false
}

// End ends one session. It reports false if there is no such session.
func (s *Sessions) End(id string) (bool, error) {
	n, err := s.end(func(v Session) bool { return v.ID == id })
	return n > 0, err
}

// EndUser ends all sessions of a user.
func (s *Sessions) EndUser(user string) error {
	_, err := s.end(func(v Session) bool { return v.User == user })
	return err
}

func (s *Sessions) end(which func(Session) bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var keys []string
	for k, v := range s.m {
		if which(v) {
			// Ends at once, even if the disk then fails.
			delete(s.m, k)
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return 0, nil
	}
	if err := s.disk.DeleteSessions(keys); err != nil {
		return len(keys), errors.Join(errors.New("the sign-in has ended, but it could return when the control node restarts"), err)
	}
	return len(keys), nil
}

// Limiter slows down password guessing. After a few failures for a key, tries
// are refused for a time that doubles with each further failure.
type Limiter struct {
	mu      sync.Mutex
	m       map[string]failures
	cleaned time.Time
}

type failures struct {
	count int
	until time.Time
}

const (
	freeTries  = 5
	maxLockout = 15 * time.Minute
)

// Try reports whether a try may go ahead now. It counts as a failure under every
// key until Succeeded is called, so that simultaneous tries cannot slip through.
// A refused try is not counted.
func (l *Limiter) Try(now time.Time, keys ...string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		if now.Before(l.m[k].until) {
			return false
		}
	}
	if l.m == nil {
		l.m = map[string]failures{}
	}
	if len(l.m) > 10_000 && now.Sub(l.cleaned) > time.Minute {
		l.cleaned = now
		for k, f := range l.m {
			if now.Sub(f.until) > maxLockout {
				delete(l.m, k)
			}
		}
	}
	for _, k := range keys {
		f := l.m[k]
		f.count++
		f.until = now
		if over := f.count - freeTries; over >= 0 {
			f.until = now.Add(min(maxLockout, time.Second<<min(over, 10)))
		}
		l.m[k] = f
	}
	return true
}

// Succeeded forgets earlier failures.
func (l *Limiter) Succeeded(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		delete(l.m, k)
	}
}
