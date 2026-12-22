package auth

import (
	"encoding/base64"
	"maps"
	"sync"
	"time"
)

// SessionLife is how long a sign-in lasts.
const SessionLife = 12 * time.Hour

// Session is one signed-in browser.
type Session struct {
	User    string
	Expires time.Time
}

// Sessions keeps sessions in memory, so restarting the control node signs
// everyone out. Only hashes of the tokens are kept.
type Sessions struct {
	mu sync.Mutex
	m  map[string]Session
}

// Create starts a session and returns its secret token.
func (s *Sessions) Create(user string) string {
	token := RandomToken(32)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]Session{}
	}
	now := time.Now()
	for k, v := range s.m {
		if now.After(v.Expires) {
			delete(s.m, k)
		}
	}
	s.m[string(Hash(token))] = Session{User: user, Expires: now.Add(SessionLife)}
	return base64.RawURLEncoding.EncodeToString(token)
}

// Get finds the session that a token belongs to.
func (s *Sessions) Get(token string) (Session, bool) {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return Session{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[string(Hash(b))]
	return v, ok && time.Now().Before(v.Expires)
}

// Delete ends a session.
func (s *Sessions) Delete(token string) {
	if b, err := base64.RawURLEncoding.DecodeString(token); err == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.m, string(Hash(b)))
	}
}

// DeleteUser ends all sessions of a user.
func (s *Sessions) DeleteUser(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.DeleteFunc(s.m, func(_ string, v Session) bool { return v.User == user })
}

// Limiter slows down password guessing. After a few failures for a key, tries
// are refused for a time that doubles with each further failure.
type Limiter struct {
	mu sync.Mutex
	m  map[string]failures
}

type failures struct {
	count int
	until time.Time
}

const (
	freeTries  = 5
	maxLockout = 15 * time.Minute
)

// Allow reports whether a try may go ahead now.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return !now.Before(l.m[key].until)
}

// Failed records a failed try.
func (l *Limiter) Failed(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string]failures{}
	}
	if len(l.m) > 10_000 {
		for k, f := range l.m {
			if now.Sub(f.until) > maxLockout {
				delete(l.m, k)
			}
		}
	}
	f := l.m[key]
	f.count++
	f.until = now
	if over := f.count - freeTries; over >= 0 {
		f.until = now.Add(min(maxLockout, time.Second<<min(over, 10)))
	}
	l.m[key] = f
}

// Succeeded forgets earlier failures.
func (l *Limiter) Succeeded(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}
