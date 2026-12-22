// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package store keeps the cluster's configuration as a log of signed changes.
//
// Every change is signed by the control node that recorded it and contains the
// hash of the change before it, so later editing of the log is detected. The
// current configuration is rebuilt by replaying the log. This is the base for
// copying changes between control nodes, which is not built yet.
package store

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"go.etcd.io/bbolt"
	bolterrors "go.etcd.io/bbolt/errors"
)

var (
	bucketEvents   = []byte("events")
	bucketAudit    = []byte("audit")
	bucketSessions = []byte("sessions")
)

// auditKeep is how many audit entries are kept.
const auditKeep = 100_000

// Event is one entry in the log. Its JSON form is what gets signed.
type Event struct {
	Seq uint64 `json:"seq"`
	// Time is for people to read. Nothing is decided from it.
	Time   time.Time `json:"time"`
	Node   string    `json:"node"`
	Actor  string    `json:"actor"`
	Change Change    `json:"change"`
	Prev   []byte    `json:"prev"`
}

type signedEvent struct {
	Body []byte `json:"body"`
	Sig  []byte `json:"sig"`
}

// AuditEntry records something a person or a radio did.
type AuditEntry struct {
	Time   time.Time `json:"time"`
	Actor  string    `json:"actor"`
	Action string    `json:"action"`
	Detail string    `json:"detail,omitempty"`
}

// Store is the control node's database.
type Store struct {
	db   *bbolt.DB
	node string
	key  ed25519.PrivateKey

	mu       sync.Mutex
	seq      uint64
	prev     []byte
	state    atomic.Pointer[State]
	onChange func(*State)
}

// Open opens or creates the database in dir and verifies the whole log. The
// node name and key identify the control node that signs new changes.
func Open(dir, node string, key ed25519.PrivateKey) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	db, err := bbolt.Open(filepath.Join(dir, "lfmconnect.db"), 0o600, &bbolt.Options{Timeout: time.Second})
	if errors.Is(err, bolterrors.ErrTimeout) {
		return nil, errors.New("the database is in use by another control node process")
	}
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, node: node, key: key}
	if err := s.load(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	err := s.db.Update(func(tx *bbolt.Tx) error {
		for _, b := range [][]byte{bucketEvents, bucketAudit, bucketSessions} {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	state := &State{Users: map[string]User{}, Talkgroups: map[string]Talkgroup{}, Radios: map[string]Radio{}}
	pub := s.key.Public().(ed25519.PublicKey)
	err = s.db.View(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketEvents).ForEach(func(k, v []byte) error {
			seq := binary.BigEndian.Uint64(k)
			var se signedEvent
			var e Event
			if err := json.Unmarshal(v, &se); err != nil {
				return fmt.Errorf("change %d is damaged: %w", seq, err)
			}
			if !ed25519.Verify(pub, se.Body, se.Sig) {
				return fmt.Errorf("change %d has a wrong signature", seq)
			}
			if err := json.Unmarshal(se.Body, &e); err != nil {
				return fmt.Errorf("change %d is damaged: %w", seq, err)
			}
			if e.Seq != seq || e.Seq != s.seq+1 || !bytes.Equal(e.Prev, s.prev) {
				return fmt.Errorf("change %d does not follow the one before it", seq)
			}
			next, err := state.apply(e.Change)
			if err != nil {
				return fmt.Errorf("change %d: %w", seq, err)
			}
			state = next
			s.advance(e.Seq, se.Body)
			return nil
		})
	})
	if err != nil {
		return fmt.Errorf("the change log cannot be trusted: %w", err)
	}
	s.state.Store(state)
	return nil
}

func (s *Store) advance(seq uint64, body []byte) {
	h := sha256.Sum256(body)
	s.seq, s.prev = seq, h[:]
}

// State returns the current configuration. Callers must not modify it.
func (s *Store) State() *State { return s.state.Load() }

// OnChange sets a function that is called with the new state after each change.
func (s *Store) OnChange(f func(*State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = f
}

// Commit checks, signs and saves a change made by actor. The optional guard
// runs against the state that the change applies to, which makes
// check-and-change atomic.
func (s *Store) Commit(actor string, c Change, guard func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.state.Load()
	if guard != nil {
		if err := guard(cur); err != nil {
			return err
		}
	}
	next, err := cur.apply(c)
	if err != nil {
		return err
	}
	body, err := json.Marshal(Event{
		Seq: s.seq + 1, Time: time.Now().UTC(), Node: s.node, Actor: actor, Change: c, Prev: s.prev,
	})
	if err != nil {
		return err
	}
	rec, err := json.Marshal(signedEvent{Body: body, Sig: ed25519.Sign(s.key, body)})
	if err != nil {
		return err
	}
	err = s.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketEvents).Put(binary.BigEndian.AppendUint64(nil, s.seq+1), rec)
	})
	if err != nil {
		return fmt.Errorf("saving the change: %w", err)
	}
	s.advance(s.seq+1, body)
	s.state.Store(next)
	if s.onChange != nil {
		s.onChange(next)
	}
	return nil
}

// Audit saves an audit entry.
func (s *Store) Audit(actor, action, detail string) error {
	b, err := json.Marshal(AuditEntry{Time: time.Now().UTC(), Actor: actor, Action: action, Detail: detail})
	if err != nil {
		return err
	}
	// Batch joins entries written at the same time into one disk write.
	return s.db.Batch(func(tx *bbolt.Tx) error {
		bkt := tx.Bucket(bucketAudit)
		seq, err := bkt.NextSequence()
		if err != nil {
			return err
		}
		if seq > auditKeep {
			if err := bkt.Delete(binary.BigEndian.AppendUint64(nil, seq-auditKeep)); err != nil {
				return err
			}
		}
		return bkt.Put(binary.BigEndian.AppendUint64(nil, seq), b)
	})
}

// RecentAudit returns the newest entries, newest first.
func (s *Store) RecentAudit(limit int) ([]AuditEntry, error) {
	entries := []AuditEntry{}
	err := s.db.View(func(tx *bbolt.Tx) error {
		c := tx.Bucket(bucketAudit).Cursor()
		for k, v := c.Last(); k != nil && len(entries) < limit; k, v = c.Prev() {
			var e AuditEntry
			if err := json.Unmarshal(v, &e); err != nil {
				return err
			}
			entries = append(entries, e)
		}
		return nil
	})
	return entries, err
}

// LoadSessions returns the saved sign-ins. They belong to this control node
// only, so they are not part of the change log.
func (s *Store) LoadSessions() (map[string][]byte, error) {
	m := map[string][]byte{}
	err := s.db.View(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketSessions).ForEach(func(k, v []byte) error {
			m[string(k)] = bytes.Clone(v)
			return nil
		})
	})
	return m, err
}

// SaveSession saves a sign-in.
func (s *Store) SaveSession(key string, data []byte) error {
	return s.db.Update(func(tx *bbolt.Tx) error { return tx.Bucket(bucketSessions).Put([]byte(key), data) })
}

// DeleteSessions deletes saved sign-ins.
func (s *Store) DeleteSessions(keys []string) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		for _, k := range keys {
			if err := tx.Bucket(bucketSessions).Delete([]byte(k)); err != nil {
				return err
			}
		}
		return nil
	})
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }
