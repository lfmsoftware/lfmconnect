// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"bytes"
	"crypto/x509"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"sync"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

// uplink chooses the control node that this radio node uses. All of the node's
// radios always use the same one, so that a radio never has two that tell it
// what to transmit.
//
// The control node sends the list of all control nodes in the cluster. When the
// one in use cannot be reached, the node goes on to the next one, and stays
// there until that one fails too.
type uplink struct {
	id  *Identity
	dir string // empty if the list is not saved
	log *slog.Logger

	mu       sync.Mutex
	list     []*target
	current  *target
	failures int
	wake     chan struct{} // closed when it is worth trying again at once
}

// target is one control node.
type target struct {
	link.ControlAddress
	client *http.Client
	left   chan struct{} // closed when the node goes on to another one
}

// triesBeforeMoving is how many times in a row a control node must fail.
const triesBeforeMoving = 2

var errMoved = errors.New("this radio node uses another control node now")

func newUplink(id *Identity, dir string, log *slog.Logger) (*uplink, error) {
	u := &uplink{id: id, dir: dir, log: log, wake: make(chan struct{})}
	if err := u.use(id.Controls); err != nil {
		return nil, err
	}
	u.current = u.list[0]
	return u, nil
}

// use makes the list from addresses. The control node that enrolled this node is
// always on it, because its address was good once.
func (u *uplink) use(addresses []link.ControlAddress) error {
	home := link.ControlAddress{Address: u.id.Address, CA: u.id.CA}
	if !slices.ContainsFunc(addresses, func(a link.ControlAddress) bool { return bytes.Equal(a.CA, home.CA) }) {
		addresses = append(slices.Clone(addresses), home)
	}
	var list []*target
	for _, a := range addresses {
		if i := slices.IndexFunc(u.list, func(t *target) bool { return t.Address == a.Address && bytes.Equal(t.CA, a.CA) }); i >= 0 {
			list = append(list, u.list[i])
			continue
		}
		conf, err := u.id.tlsConfig(a.CA)
		if err != nil {
			return err
		}
		list = append(list, &target{
			ControlAddress: a, client: &http.Client{Transport: &http.Transport{TLSClientConfig: conf}}, left: make(chan struct{}),
		})
	}
	u.list = list
	return nil
}

// goal returns the control node to connect to. The channel closes when the
// connection must end, because the node goes on to another one.
func (u *uplink) goal() (*target, <-chan struct{}) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.current, u.current.left
}

// several reports whether there is anywhere else to go.
func (u *uplink) several() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.list) > 1
}

// woken returns a channel that closes when it is worth trying again at once.
func (u *uplink) woken() <-chan struct{} {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.wake
}

// connected notes that the control node works.
func (u *uplink) connected() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.failures = 0
	u.wakeAll()
}

func (u *uplink) wakeAll() {
	close(u.wake)
	u.wake = make(chan struct{})
}

// failed notes that the control node could not be reached.
func (u *uplink) failed() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.failures++; u.failures < triesBeforeMoving || len(u.list) < 2 {
		return
	}
	u.moveTo(u.list[(slices.Index(u.list, u.current)+1)%len(u.list)])
}

func (u *uplink) moveTo(t *target) {
	u.log.Warn("going on to another control node", "address", t.Address)
	close(u.current.left)
	u.current.client.CloseIdleConnections()
	u.current.left = make(chan struct{}) // for the next time
	u.current, u.failures = t, 0
	u.wakeAll()
}

// update takes a new list into use and saves it.
func (u *uplink) update(addresses []link.ControlAddress) {
	u.mu.Lock()
	defer u.mu.Unlock()
	same := slices.EqualFunc(addresses, u.id.Controls, func(a, b link.ControlAddress) bool {
		return a.Name == b.Name && a.Address == b.Address && bytes.Equal(a.CA, b.CA)
	})
	if same {
		return
	}
	for _, a := range addresses {
		if _, err := x509.ParseCertificate(a.CA); err != nil || a.Address == "" {
			u.log.Error("the list of control nodes is not usable")
			return
		}
	}
	if err := u.use(addresses); err != nil {
		u.log.Error("the list of control nodes is not usable", "error", err)
		return
	}
	id := *u.id
	id.Controls = slices.Clone(addresses)
	u.id = &id
	if u.dir != "" {
		if err := id.save(u.dir); err != nil {
			u.log.Error("could not save the list of control nodes", "error", err)
		}
	}
	u.log.Info("got the list of control nodes", "count", len(addresses))
	if !slices.Contains(u.list, u.current) {
		// Either it has left the cluster or its address is another one now.
		u.moveTo(u.list[0])
	}
}
