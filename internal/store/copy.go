// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.etcd.io/bbolt"
)

// This file is about the control nodes' copies of the log.

func (s *Store) isMain() bool {
	return !s.outdated && (s.log.state.Main == "" || s.log.state.Main == s.node)
}

// IsMain reports whether this control node makes the changes.
func (s *Store) IsMain() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isMain()
}

// Outdated stops this control node from making changes, because another one has
// taken over as the main one.
func (s *Store) Outdated() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outdated = true
}

// OnEvent sets a function that is called for each change copied from another
// control node. It must not call the store.
func (s *Store) OnEvent(f func(Change)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onEvent = f
}

// Position returns the number and the hash of the newest change.
func (s *Store) Position() (seq uint64, hash []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log.seq, bytes.Clone(s.log.prev)
}

// Root returns the key that signed the first change.
func (s *Store) Root() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return bytes.Clone(s.root)
}

// Has reports whether the log has this change at this place.
func (s *Store) Has(seq uint64, hash []byte) (bool, error) {
	if seq == 0 {
		return true, nil
	}
	has := false
	err := s.db.View(func(tx *bbolt.Tx) error {
		v := tx.Bucket(bucketEvents).Get(seqKey(seq))
		if v == nil {
			return nil
		}
		var se signedEvent
		if err := json.Unmarshal(v, &se); err != nil {
			return err
		}
		h := sha256.Sum256(se.Body)
		has = bytes.Equal(h[:], hash)
		return nil
	})
	return has, err
}

// Records returns the saved changes after number seq, up to about maxBytes of
// them but at least one if there is any.
func (s *Store) Records(seq uint64, maxBytes int) ([][]byte, error) {
	var records [][]byte
	err := s.db.View(func(tx *bbolt.Tx) error {
		c := tx.Bucket(bucketEvents).Cursor()
		for k, v := c.Seek(seqKey(seq + 1)); k != nil; k, v = c.Next() {
			if maxBytes -= len(v); maxBytes < 0 && len(records) > 0 {
				break
			}
			records = append(records, bytes.Clone(v))
		}
		return nil
	})
	return records, err
}

// Append adds changes copied from another control node. It checks them in the
// same way as at the start. If one cannot be used, those before it are kept.
func (s *Store) Append(records [][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.log
	var changes []Change
	var bad error
	for _, r := range records {
		var c Change
		if next, c, bad = next.follow(r); bad != nil {
			break
		}
		changes = append(changes, c)
	}
	if len(changes) > 0 {
		if err := s.save(records[:len(changes)]); err != nil {
			return err
		}
		s.moveTo(next, changes)
	}
	return bad
}

func (s *Store) moveTo(next position, changes []Change) {
	s.log = next
	s.outdated = false
	for _, c := range changes {
		// The main control node has disabled the user, so the block has done
		// its work. If it cannot be deleted, the user just stays blocked.
		if c.SetDisabled != nil && c.SetDisabled.Disabled {
			_ = s.unblock(c.SetDisabled.User)
		}
	}
	if s.onEvent != nil {
		for _, c := range changes {
			s.onEvent(c)
		}
	}
	s.publish()
}

// Replay checks a whole log and returns the configuration that it leads to.
func Replay(root []byte, records [][]byte) (*State, error) {
	p, _, err := replay(root, records)
	return p.state, err
}

func replay(root []byte, records [][]byte) (position, []Change, error) {
	if len(root) != ed25519.PublicKeySize {
		return position{}, nil, errors.New("the cluster's first key is missing")
	}
	p := startOf(root)
	changes := make([]Change, 0, len(records))
	for _, r := range records {
		next, c, err := p.follow(r)
		if err != nil {
			return position{}, nil, err
		}
		p, changes = next, append(changes, c)
	}
	return p, changes, nil
}

// Replace puts another log in the place of this one, and returns how many
// changes only the old one had. The old log stays in the database under another
// name. A control node that already belongs to a cluster accepts only a log of
// the same cluster.
func (s *Store) Replace(root []byte, records [][]byte) (lost int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, changes, err := replay(root, records)
	if err != nil {
		return 0, err
	}
	if next.state.Cluster == nil {
		return 0, errors.New("the copied log is empty")
	}
	err = s.db.Update(func(tx *bbolt.Tx) error {
		old := tx.Bucket(bucketEvents)
		if first := old.Get(seqKey(1)); first != nil {
			if !bytes.Equal(first, records[0]) || !s.root.Equal(ed25519.PublicKey(root)) {
				return errors.New("the copied log belongs to another cluster")
			}
			archive, err := tx.CreateBucket(fmt.Appendf(nil, "events until %s", time.Now().UTC().Format(time.RFC3339Nano)))
			if err != nil {
				return err
			}
			err = old.ForEach(func(k, v []byte) error {
				if seq := binary.BigEndian.Uint64(k); seq > uint64(len(records)) || !bytes.Equal(v, records[seq-1]) {
					lost++
				}
				return archive.Put(k, v)
			})
			if err != nil {
				return err
			}
		}
		if err := tx.DeleteBucket(bucketEvents); err != nil {
			return err
		}
		fresh, err := tx.CreateBucket(bucketEvents)
		if err != nil {
			return err
		}
		for i, r := range records {
			if err := fresh.Put(seqKey(uint64(i)+1), r); err != nil { //nolint:gosec // not negative
				return err
			}
		}
		return tx.Bucket(bucketCluster).Put(keyRoot, root)
	})
	if err != nil {
		return 0, err
	}
	s.root = bytes.Clone(root)
	s.moveTo(next, changes)
	return lost, nil
}

// Block says who blocked a user, and when.
type Block struct {
	By   string    `json:"by"`
	Time time.Time `json:"time"`
}

// BlockUser blocks a user on this control node only, until the main one has
// disabled them. That is for when the main control node cannot be reached. It
// cannot be used against a cluster manager, because it needs only this control
// node.
func (s *Store) BlockUser(user, by string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.log.state.Users[user]; !ok {
		return errors.New("no such user")
	}
	if s.log.state.Manages(user, RightClusterManager) {
		return errors.New("a cluster manager can only be disabled on the main control node")
	}
	b := Block{By: by, Time: time.Now().UTC()}
	v, err := json.Marshal(b)
	if err != nil {
		return err
	}
	err = s.db.Update(func(tx *bbolt.Tx) error { return tx.Bucket(bucketBlocked).Put([]byte(user), v) })
	if err != nil {
		return err
	}
	s.blocked[user] = b
	s.publish()
	return nil
}

// Blocked returns the users that are blocked on this control node only.
func (s *Store) Blocked() map[string]Block {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := map[string]Block{}
	for k, v := range s.blocked {
		m[k] = v
	}
	return m
}

// UnblockUser ends a block that was made here.
func (s *Store) UnblockUser(user string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.unblock(user); err != nil {
		return err
	}
	s.publish()
	return nil
}

func (s *Store) unblock(user string) error {
	if _, ok := s.blocked[user]; !ok {
		return nil
	}
	if err := s.db.Update(func(tx *bbolt.Tx) error { return tx.Bucket(bucketBlocked).Delete([]byte(user)) }); err != nil {
		return err
	}
	delete(s.blocked, user)
	return nil
}

// endedKeep is how long an ended sign-in is remembered. No sign-in lasts longer.
const endedKeep = 31 * 24 * time.Hour

// EndSession remembers that a sign-in has ended, so that the other control nodes
// end it too, and so that it cannot continue from one of them.
func (s *Store) EndSession(id string, at time.Time) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(bucketEnded)
		if b.Get([]byte(id)) != nil {
			return nil
		}
		var old [][]byte
		err := b.ForEach(func(k, v []byte) error {
			if t, err := time.Parse(time.RFC3339, string(v)); err != nil || time.Since(t) > endedKeep {
				old = append(old, bytes.Clone(k))
			}
			return nil
		})
		if err != nil {
			return err
		}
		for _, k := range old {
			if err := b.Delete(k); err != nil {
				return err
			}
		}
		return b.Put([]byte(id), []byte(at.UTC().Format(time.RFC3339)))
	})
}

// EndedSessions returns the sign-ins that EndSession was called for.
func (s *Store) EndedSessions() (map[string]time.Time, error) {
	m := map[string]time.Time{}
	err := s.db.View(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketEnded).ForEach(func(k, v []byte) error {
			if t, err := time.Parse(time.RFC3339, string(v)); err == nil {
				m[string(k)] = t
			}
			return nil
		})
	})
	return m, err
}
