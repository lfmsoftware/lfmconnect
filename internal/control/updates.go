// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/coder/websocket"

	"github.com/khuopio/lfmconnect/internal/link"
	"github.com/khuopio/lfmconnect/internal/version"
)

const (
	updateCheckInterval = 10 * time.Second
	// updateGiveUp is how long a node that disappears while downloading or
	// installing keeps its turn.
	updateGiveUp = 10 * time.Minute
)

// nodeUpdate is the update file for one kind of radio node image. The control
// node only passes it on: the nodes check its signature.
type nodeUpdate struct {
	path    string
	version string
	size    int64
}

var updateFile = regexp.MustCompile(`^lfmconnect-node-([a-z0-9]+)_([0-9]+\.[0-9]+\.[0-9]+)\.raucb$`)

// findUpdates looks for update files, by platform. No folder means no updates.
func findUpdates(dir string, log *slog.Logger) map[string]nodeUpdate {
	found := map[string]nodeUpdate{}
	if dir == "" {
		return found
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Info("there are no updates for radio nodes", "why", err)
		return found
	}
	for _, e := range entries {
		m := updateFile.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		u := nodeUpdate{path: filepath.Join(dir, e.Name()), version: "v" + m[2], size: info.Size()}
		if old, ok := found[m[1]]; !ok || version.Newer(u.version, old.version) {
			found[m[1]] = u
		}
	}
	for platform, u := range found {
		log.Info("found an update for radio nodes", "platform", platform, "version", u.version)
	}
	return found
}

// serveUpdate sends an update file to a connected radio node. Ranges let a node
// continue after a broken connection.
func (s *Server) serveUpdate(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.acceptedNode(r); !ok {
		http.Error(w, "this radio node is not accepted", http.StatusForbidden)
		return
	}
	u, ok := s.updates[r.URL.Query().Get("platform")]
	if !ok || u.version != r.URL.Query().Get("version") {
		http.Error(w, "there is no such update", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, u.path)
}

// turn is the node that is being updated. Nodes take turns, so a bad version
// stops at the first one, and most radios are always on the air.
type turn struct {
	id         string
	state      link.UpdateState
	lastSeen   time.Time
	restarting bool
}

// updatable is what the choice of the next node depends on.
type updatable struct {
	id, platform, version string
	status                link.UpdateStatus
}

// nextUpdate decides which node to offer an update, if any. nodes are the
// connected ones.
func nextUpdate(t *turn, nodes []updatable, updates map[string]nodeUpdate, now time.Time) (id string, u nodeUpdate) {
	slices.SortFunc(nodes, func(a, b updatable) int { return cmp.Compare(a.id, b.id) })
	for _, n := range nodes {
		if n.id != t.id {
			continue
		}
		t.state, t.lastSeen = n.status.State, now
		done := n.version == updates[n.platform].version && n.status.State == link.UpdateIdle
		if done || n.status.State == link.UpdateFailed {
			*t = turn{}
		} else if n.status.State == link.UpdateReady || n.status.State == link.UpdateRestarting {
			// It may be gone at any time now, and must come back.
			t.restarting = true
		}
	}
	if t.id != "" && !t.restarting && now.Sub(t.lastSeen) > updateGiveUp {
		*t = turn{}
	}
	// One failure stops the version for everyone, until that node has tried it
	// again and it worked.
	for _, n := range nodes {
		if n.status.State == link.UpdateFailed && n.status.Version == updates[n.platform].version {
			return "", nodeUpdate{}
		}
	}
	for _, n := range nodes {
		u := updates[n.platform]
		if (t.id == "" || t.id == n.id) && n.status.State == link.UpdateIdle && version.Newer(u.version, n.version) {
			*t = turn{id: n.id, state: link.UpdateIdle, lastSeen: now}
			return n.id, u
		}
	}
	return "", nodeUpdate{}
}

func (s *Server) runUpdates(ctx context.Context) {
	if len(s.updates) == 0 {
		return
	}
	var t turn
	tick := time.NewTicker(updateCheckInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		s.mu.Lock()
		links := maps.Clone(s.radios)
		s.mu.Unlock()
		nodes := make([]updatable, 0, len(links))
		for id, l := range links {
			l.mu.Lock()
			if l.hello.Platform != "" && l.update.State != "" {
				nodes = append(nodes, updatable{id: id, platform: l.hello.Platform, version: l.hello.Version, status: l.update})
			}
			l.mu.Unlock()
		}
		id, u := nextUpdate(&t, nodes, s.updates, time.Now())
		if id == "" {
			continue
		}
		s.log.Info("offering an update to a radio node", "radio", links[id].radio.Name, "version", u.version)
		if err := links[id].send(ctx, link.ToNode{Update: &link.UpdateOffer{Version: u.version, Size: u.size}}); err != nil {
			s.log.Warn("could not offer the update", "error", err)
		}
	}
}

// updating returns the update's state for the Management page, or nil when there
// is nothing to tell.
func (l *radioLink) updating() *link.UpdateStatus {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.update.State == "" || l.update.State == link.UpdateIdle {
		return nil
	}
	u := l.update
	return &u
}

func (l *radioLink) send(ctx context.Context, m link.ToNode) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
	defer cancel()
	return l.conn.Write(ctx, websocket.MessageText, b)
}
