// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/auth"
)

// A cluster can have several control nodes. One of them is the main one, and
// only it makes changes. The others copy its log, check every signature in it,
// and work from the copy, also when the main one cannot be reached.
//
// A control node that is not the main one can therefore never change who is in
// charge, even if somebody has broken into it. The main one is trusted, but two
// things need more than its signature:
//
//   - A cluster manager's passkey approves each control node that joins or is
//     removed. A stolen sign-in is not enough.
//   - The master recovery key moves the role of the main control node.
//
// Every control node checks both by itself.

// ControlNode is a member of the cluster.
type ControlNode struct {
	Name string `json:"name"`
	// CA is the node's own certificate authority. Its key also signs the log
	// while the node is the main one.
	CA []byte `json:"ca"`
	// Address is the host and port for radio nodes and other control nodes.
	Address string `json:"address"`
	// Web is where users open the control node, such as https://cn2.example.com.
	Web string `json:"web"`
	// Removed nodes stay on the list, so that they can never return with an
	// old approval. Radio nodes that they enrolled keep their certificates.
	Removed bool `json:"removed,omitempty"`
}

// Key returns the node's public key.
func (n ControlNode) Key() (ed25519.PublicKey, error) {
	ca, err := x509.ParseCertificate(n.CA)
	if err != nil {
		return nil, errors.New("the control node's certificate is not usable")
	}
	k, ok := ca.PublicKey.(ed25519.PublicKey)
	if !ok || !ca.IsCA || ca.CheckSignatureFrom(ca) != nil {
		return nil, errors.New("the control node's certificate is not usable")
	}
	return k, nil
}

func (n ControlNode) validate() error {
	if n.Name == "" || len(n.Name) > 253 || strings.ContainsAny(n.Name, " \t\r\n\"/:@") {
		return errors.New("the control node's name is not usable")
	}
	if host, port, err := net.SplitHostPort(n.Address); err != nil || host == "" || port == "" {
		return errors.New("the control node's address for radio nodes is not usable")
	}
	u, err := url.Parse(n.Web)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || n.Web != "https://"+u.Host {
		return errors.New("the control node's web address is not usable")
	}
	_, err = n.Key()
	return err
}

// Fingerprint is a control node's key in a form that people can compare.
func Fingerprint(ca []byte) string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	h := sha256.Sum256(ca)
	var b strings.Builder
	for i := range 20 { // 100 bits
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteByte(letters[h[i]&31])
	}
	return b.String()
}

// Passkey is a public key whose private half is in a user's phone, computer or
// security key.
type Passkey struct {
	ID     []byte    `json:"id"`
	Key    []byte    `json:"key"`
	Domain string    `json:"domain"`
	Name   string    `json:"name"`
	Added  time.Time `json:"added"`
}

// NewPasskey adds a passkey to a user.
type NewPasskey struct {
	User    string  `json:"user"`
	Passkey Passkey `json:"passkey"`
}

// OldPasskey removes a passkey from a user.
type OldPasskey struct {
	User string `json:"user"`
	ID   []byte `json:"id"`
}

// Approval is a cluster manager's signature under one change.
type Approval struct {
	User   string             `json:"user"`
	Answer auth.PasskeyAnswer `json:"answer"`
}

// ControlJoin adds a control node.
type ControlJoin struct {
	Node     ControlNode `json:"node"`
	Approval Approval    `json:"approval"`
}

// ControlLeave removes a control node for good.
type ControlLeave struct {
	Name     string   `json:"name"`
	Approval Approval `json:"approval"`
}

// Takeover makes another control node the main one.
type Takeover struct {
	Name string `json:"name"`
	// Term numbers the takeovers, from 1.
	Term int `json:"term"`
	// Signature is made with the master recovery key.
	Signature []byte `json:"signature"`
}

// What a passkey or the recovery key signs. These texts must never change.

func approvalChallenge(text string) []byte {
	h := sha256.Sum256([]byte("LFMconnect approval\x00" + text))
	return h[:]
}

// JoinChallenge is what a manager's passkey signs to add a control node.
func JoinChallenge(cluster *Cluster, n ControlNode) []byte {
	return approvalChallenge(fmt.Sprintf("add control node %q %x %q %q to %x", n.Name, n.CA, n.Address, n.Web, cluster.RecoveryKey))
}

// LeaveChallenge is what a manager's passkey signs to remove a control node.
func LeaveChallenge(cluster *Cluster, n ControlNode) []byte {
	return approvalChallenge(fmt.Sprintf("remove control node %q %x from %x", n.Name, n.CA, cluster.RecoveryKey))
}

// TakeoverStatement is what the master recovery key signs.
func TakeoverStatement(n ControlNode, term int) []byte {
	return fmt.Appendf(nil, "LFMconnect takeover\x00main control node %q %x term %d", n.Name, n.CA, term)
}

// CheckTakeover checks the recovery key's signature.
func (s *State) CheckTakeover(t Takeover) error {
	n, ok := s.ControlNodes[t.Name]
	if !ok || n.Removed {
		return errors.New("no such control node")
	}
	if t.Term <= s.Term {
		return errors.New("another control node has taken over in the meantime")
	}
	if len(s.Cluster.RecoveryKey) != ed25519.PublicKeySize ||
		!ed25519.Verify(s.Cluster.RecoveryKey, TakeoverStatement(n, t.Term), t.Signature) {
		return errors.New("these parts do not make the recovery key of this cluster")
	}
	return nil
}

// Members returns the control nodes that have not been removed: the main one
// first, then by name.
func (s *State) Members() []ControlNode {
	var list []ControlNode
	for _, n := range s.ControlNodes {
		if !n.Removed {
			list = append(list, n)
		}
	}
	slices.SortFunc(list, func(a, b ControlNode) int {
		if (a.Name == s.Main) != (b.Name == s.Main) {
			if a.Name == s.Main {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return list
}

// approve checks that a cluster manager's passkey signed the challenge.
func (s *State) approve(a Approval, challenge []byte) error {
	if !s.Manages(a.User, RightClusterManager) {
		return errors.New("only a cluster manager can approve this")
	}
	for _, p := range s.Users[a.User].Passkeys {
		if bytes.Equal(p.ID, a.Answer.ID) {
			return auth.CheckPasskey(p.Key, p.Domain, challenge, a.Answer)
		}
	}
	return errors.New("the passkey was not accepted")
}

func (s *State) startControlNodes(n ControlNode) error {
	if len(s.ControlNodes) > 0 {
		return errors.New("the cluster already has a list of control nodes")
	}
	if err := n.validate(); err != nil {
		return err
	}
	s.ControlNodes[n.Name], s.Main = n, n.Name
	return nil
}

func (s *State) addControlNode(j ControlJoin) error {
	if len(s.ControlNodes) == 0 {
		return errors.New("the cluster has no list of control nodes yet")
	}
	j.Node.Removed = false
	if err := s.CheckNew(j.Node); err != nil {
		return err
	}
	if err := s.approve(j.Approval, JoinChallenge(s.Cluster, j.Node)); err != nil {
		return err
	}
	s.ControlNodes[j.Node.Name] = j.Node
	return nil
}

// CheckNew reports why a control node could not be added.
func (s *State) CheckNew(n ControlNode) error {
	if err := n.validate(); err != nil {
		return err
	}
	for _, o := range s.ControlNodes {
		switch {
		case strings.EqualFold(o.Name, n.Name):
			return errors.New("a control node with this name is or has been in the cluster. Give the new one a name of its own")
		case bytes.Equal(o.CA, n.CA):
			return errors.New("this control node is or has been in the cluster")
		case !o.Removed && (strings.EqualFold(o.Web, n.Web) || strings.EqualFold(o.Address, n.Address)):
			return errors.New("another control node has the same address")
		}
	}
	return nil
}

func (s *State) removeControlNode(l ControlLeave) error {
	n, ok := s.ControlNodes[l.Name]
	if !ok || n.Removed {
		return errors.New("no such control node")
	}
	if n.Name == s.Main {
		return errors.New("the main control node cannot be removed")
	}
	if err := s.approve(l.Approval, LeaveChallenge(s.Cluster, n)); err != nil {
		return err
	}
	n.Removed = true
	s.ControlNodes[n.Name] = n
	return nil
}

func (s *State) addPasskey(p NewPasskey) error {
	u, ok := s.Users[p.User]
	if !ok {
		return errors.New("no such user")
	}
	if len(p.Passkey.ID) == 0 || len(p.Passkey.ID) > 1023 || p.Passkey.Domain == "" {
		return errors.New("the passkey was not accepted")
	}
	if _, err := auth.ParsePasskeyKey(p.Passkey.Key); err != nil {
		return err
	}
	if _, _, taken := s.FindPasskey(p.Passkey.ID); taken {
		return errors.New("this passkey is already in use")
	}
	if len(u.Passkeys) >= maxPasskeys {
		return fmt.Errorf("a user can have at most %d passkeys", maxPasskeys)
	}
	u.Passkeys = append(slices.Clone(u.Passkeys), p.Passkey)
	s.Users[u.ID] = u
	return nil
}

const maxPasskeys = 10

func (s *State) removePasskey(p OldPasskey) error {
	u, ok := s.Users[p.User]
	if !ok {
		return errors.New("no such user")
	}
	i := slices.IndexFunc(u.Passkeys, func(x Passkey) bool { return bytes.Equal(x.ID, p.ID) })
	if i < 0 {
		return errors.New("no such passkey")
	}
	u.Passkeys = slices.Delete(slices.Clone(u.Passkeys), i, i+1)
	s.Users[u.ID] = u
	return nil
}

// FindPasskey finds the user of a passkey.
func (s *State) FindPasskey(id []byte) (User, Passkey, bool) {
	for _, u := range s.Users {
		for _, p := range u.Passkeys {
			if bytes.Equal(p.ID, id) {
				return u, p, true
			}
		}
	}
	return User{}, Passkey{}, false
}
