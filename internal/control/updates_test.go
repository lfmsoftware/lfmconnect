// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

func TestFindUpdates(t *testing.T) {
	dir := t.TempDir()
	for name, size := range map[string]int{
		"lfmconnect-node-pc_0.1.9.raucb":     1,
		"lfmconnect-node-pc_0.1.10.raucb":    2,
		"lfmconnect-node-rpi_0.1.10.raucb":   3,
		"lfmconnect-node-pc_0.1.11.raucb.gz": 4,
		"README.md":                          5,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := findUpdates(dir, slog.New(slog.DiscardHandler))
	if len(got) != 2 || got["pc"].version != "v0.1.10" || got["pc"].size != 2 || got["rpi"].size != 3 {
		t.Errorf("found %+v", got)
	}
	if got := findUpdates("", slog.New(slog.DiscardHandler)); len(got) != 0 {
		t.Errorf("found %+v without a folder", got)
	}
}

func TestNodesTakeTurns(t *testing.T) {
	updates := map[string]nodeUpdate{"pc": {version: "v0.2.0"}, "rpi": {version: "v0.2.0"}}
	node := func(id, version string, state link.UpdateState) updatable {
		return updatable{id: id, platform: "pc", version: version, status: link.UpdateStatus{State: state, Version: "v0.2.0"}}
	}
	now := time.Now()
	var tr turn
	step := func(want string, nodes ...updatable) {
		t.Helper()
		now = now.Add(updateCheckInterval)
		if id, _ := nextUpdate(&tr, nodes, updates, now); id != want {
			t.Fatalf("offered to %q, want %q", id, want)
		}
	}
	idle, old := link.UpdateIdle, "v0.1.0"
	step("a", node("b", old, idle), node("a", old, idle))
	step("a", node("a", old, idle), node("b", old, idle)) // the offer was lost
	step("", node("a", old, link.UpdateDownloading), node("b", old, idle))
	step("", node("a", old, link.UpdateReady), node("b", old, idle))
	now = now.Add(24 * time.Hour)
	step("", node("b", old, idle)) // a must come back first
	step("", node("a", "v0.2.0", link.UpdateTrial), node("b", old, idle))
	step("b", node("a", "v0.2.0", idle), node("b", old, idle))
	step("", node("a", "v0.2.0", idle), node("b", old, link.UpdateFailed), node("c", old, idle))
	step("b", node("a", "v0.2.0", idle), node("b", old, idle), node("c", old, idle)) // b may try again
	step("c", node("a", "v0.2.0", idle), node("b", "v0.2.0", idle), node("c", old, idle))
	step("", node("c", "v0.2.0", idle), node("d", "v0.3.0", idle), node("e", "dev", idle))

	// A version that failed does not keep a node from the next one.
	failed := node("a", old, link.UpdateFailed)
	failed.status.Version = "v0.1.9"
	step("a", failed, node("b", old, idle))
	step("", node("a", "v0.2.0", idle))

	// It also counts when the node that it failed on is gone.
	step("", node("a", old, link.UpdateFailed), node("b", old, idle))
	step("", node("b", old, idle))
	now = now.Add(link.RetryUpdateAfter)
	step("b", node("b", old, idle))
	step("", node("b", "v0.2.0", idle))

	// A node that disappears while downloading does not keep the others waiting.
	step("a", node("a", old, idle), node("b", old, idle))
	step("", node("b", old, idle))
	now = now.Add(updateGiveUp)
	step("b", node("b", old, idle))
}
