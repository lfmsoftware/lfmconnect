// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package store keeps the cluster's configuration as a log of signed changes.
//
// Every change is signed by the main control node and contains the hash of the
// change before it, so later editing of the log is detected. The current
// configuration is rebuilt by replaying the log. The other control nodes keep a
// copy of the log, see copy.go.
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
	// bucketCluster has what this control node needs to know about its cluster
	// beside the log.
	bucketCluster = []byte("cluster")
	// bucketBlocked and bucketEnded are lists of users and sign-ins, see copy.go.
	bucketBlocked = []byte("blocked")
	bucketEnded   = []byte("ended")

	keyRoot = []byte("root")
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

	mu   sync.Mutex
	root ed25519.PublicKey // signed the first change
	log  position
	// blocked holds the users that were blocked here while the main control
	// node could not be reached.
	blocked map[string]Block
	// outdated is set when another control node has taken over, but its log has
	// not been copied yet.
	outdated bool
	state    atomic.Pointer[State]
	onChange func(*State)
	onEvent  func(Change)
}

// position is a place in the log, with the configuration at that place.
type position struct {
	state  *State
	signer ed25519.PublicKey // signs the next change, unless that is a takeover
	seq    uint64
	prev   []byte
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
		for _, b := range [][]byte{bucketEvents, bucketAudit, bucketSessions, bucketCluster, bucketBlocked, bucketEnded} {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.root = s.key.Public().(ed25519.PublicKey)
	s.blocked = map[string]Block{}
	err = s.db.View(func(tx *bbolt.Tx) error {
		if root := tx.Bucket(bucketCluster).Get(keyRoot); root != nil {
			s.root = bytes.Clone(root)
		}
		err := tx.Bucket(bucketBlocked).ForEach(func(k, v []byte) error {
			var b Block
			if err := json.Unmarshal(v, &b); err != nil {
				return fmt.Errorf("the list of blocked users is damaged: %w", err)
			}
			s.blocked[string(k)] = b
			return nil
		})
		if err != nil {
			return err
		}
		s.log = startOf(s.root)
		return tx.Bucket(bucketEvents).ForEach(func(k, v []byte) error {
			if seq := binary.BigEndian.Uint64(k); seq != s.log.seq+1 {
				return fmt.Errorf("change %d does not follow the one before it", seq)
			}
			next, _, err := s.log.follow(v)
			s.log = next
			return err
		})
	})
	if err != nil {
		return fmt.Errorf("the change log cannot be trusted: %w", err)
	}
	s.publish()
	return nil
}

func startOf(root ed25519.PublicKey) position {
	return position{state: NewState(), signer: root}
}

// follow checks a saved change and returns the position after it. On an error
// it returns the same position.
func (p position) follow(record []byte) (position, Change, error) {
	seq := p.seq + 1
	bad := func(format string, a ...any) (position, Change, error) {
		return p, Change{}, fmt.Errorf("change %d "+format, append([]any{seq}, a...)...)
	}
	var se signedEvent
	var e Event
	if err := json.Unmarshal(record, &se); err != nil {
		return bad("is damaged: %w", err)
	}
	if err := json.Unmarshal(se.Body, &e); err != nil {
		return bad("is damaged: %w", err)
	}
	signer := p.signer
	if e.Change.TakeOver != nil {
		// Signed by the new main control node. apply checks the recovery key.
		key, err := p.state.ControlNodes[e.Change.TakeOver.Name].Key()
		if err != nil {
			return bad("has a wrong signature")
		}
		signer = key
	}
	if !ed25519.Verify(signer, se.Body, se.Sig) {
		return bad("has a wrong signature")
	}
	if e.Seq != seq || !bytes.Equal(e.Prev, p.prev) {
		return bad("does not follow the one before it")
	}
	if e.Change.StartControlNodes != nil {
		if key, err := e.Change.StartControlNodes.Key(); err != nil || !key.Equal(signer) {
			return bad("names a wrong main control node")
		}
	}
	state, err := p.state.apply(e.Change)
	if err != nil {
		return p, Change{}, fmt.Errorf("change %d: %w", seq, err)
	}
	h := sha256.Sum256(se.Body)
	return position{state: state, signer: signer, seq: seq, prev: h[:]}, e.Change, nil
}

// publish makes the newest configuration current, with the users who are
// blocked here. The caller holds s.mu, or is the only one with s.
func (s *Store) publish() {
	state := s.log.state
	for id := range s.blocked {
		if u, ok := state.Users[id]; ok && !u.Disabled {
			if state == s.log.state {
				state = state.clone()
			}
			u.Disabled = true
			state.Users[id] = u
		}
	}
	s.state.Store(state)
	if s.onChange != nil {
		s.onChange(state)
	}
}

// State returns the current configuration. Callers must not modify it.
func (s *Store) State() *State { return s.state.Load() }

// OnChange sets a function that is called with the new state after each change.
func (s *Store) OnChange(f func(*State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = f
}

// ErrNotMain means that the change has to be made on the main control node.
var ErrNotMain = errors.New("changes are made on the main control node")

// Commit checks, signs and saves a change made by actor. The optional guard
// runs against the state that the change applies to, which makes
// check-and-change atomic.
func (s *Store) Commit(actor string, c Change, guard func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.isMain() && c.TakeOver == nil {
		return ErrNotMain
	}
	if guard != nil {
		if err := guard(s.log.state); err != nil {
			return err
		}
	}
	body, err := json.Marshal(Event{
		Seq: s.log.seq + 1, Time: time.Now().UTC(), Node: s.node, Actor: actor, Change: c, Prev: s.log.prev,
	})
	if err != nil {
		return err
	}
	rec, err := json.Marshal(signedEvent{Body: body, Sig: ed25519.Sign(s.key, body)})
	if err != nil {
		return err
	}
	// The change is checked in the same way as when it is read back, so nothing
	// can be saved that would stop the next start.
	next, _, err := s.log.follow(rec)
	if err != nil {
		if inner := errors.Unwrap(err); inner != nil {
			return inner // without the number of the change
		}
		return err
	}
	if err := s.save([][]byte{rec}); err != nil {
		return err
	}
	s.log = next
	if c.TakeOver != nil {
		s.outdated = false
	}
	s.publish()
	return nil
}

// save adds records to the end of the saved log.
func (s *Store) save(records [][]byte) error {
	err := s.db.Update(func(tx *bbolt.Tx) error {
		for i, rec := range records {
			if err := tx.Bucket(bucketEvents).Put(seqKey(s.log.seq+1+uint64(i)), rec); err != nil { //nolint:gosec // not negative
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("saving the change: %w", err)
	}
	return nil
}

func seqKey(seq uint64) []byte { return binary.BigEndian.AppendUint64(nil, seq) }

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
