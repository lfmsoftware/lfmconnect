// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"bytes"
	"crypto/rand"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
)

func newTestUpdater(t *testing.T, h http.HandlerFunc) *Updater {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	return &Updater{
		Platform: "pc", Inbox: dir, StateFile: filepath.Join(dir, "state"),
		Source: func() (string, *http.Client) { return strings.TrimPrefix(srv.URL, "https://"), srv.Client() },
		Busy:   func() bool { return false },
		Log:    slog.New(slog.DiscardHandler), quiet: 40 * time.Millisecond,
	}
}

func (u *Updater) installerSays(t *testing.T, s string) {
	t.Helper()
	if err := os.WriteFile(u.StateFile, []byte(s+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out: %s", what)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestDownloadContinuesAfterABreak(t *testing.T) {
	data := make([]byte, 200_000)
	_, _ = rand.Read(data)
	var requests atomic.Int32
	u := newTestUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != link.UpdatePath || r.URL.Query().Get("platform") != "pc" || r.URL.Query().Get("version") != "v0.2.0" {
			t.Errorf("asked for %s", r.URL)
		}
		if requests.Add(1) == 1 {
			w.Header().Set("Content-Length", "200000")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(data[:70_000])
			panic(http.ErrAbortHandler)
		}
		if r.Header.Get("Range") == "bytes=0-" {
			t.Error("the download started over")
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	})
	bundle := filepath.Join(u.Inbox, "bundle.raucb")
	waitFor(t, "the download", func() bool {
		u.Offer(t.Context(), link.UpdateOffer{Version: "v0.2.0", Size: int64(len(data))})
		return exists(bundle)
	})
	got, err := os.ReadFile(bundle) //nolint:gosec // a file of this test
	if err != nil || !bytes.Equal(got, data) {
		t.Errorf("the update is damaged: %v", err)
	}
	if s := u.Status(); s.State != link.UpdateInstalling || s.Version != "v0.2.0" {
		t.Errorf("status %+v before the installer has started", s)
	}
}

func TestRestartWaitsUntilTheRadiosAreQuiet(t *testing.T) {
	u := newTestUpdater(t, nil)
	var busy atomic.Bool
	busy.Store(true)
	u.Busy = busy.Load
	u.installerSays(t, "ready v0.2.0")
	go u.Run(t.Context())
	restart := filepath.Join(u.Inbox, "restart")
	time.Sleep(5 * u.quiet)
	if exists(restart) {
		t.Fatal("asked for a restart while a radio was in use")
	}
	busy.Store(false)
	waitFor(t, "the restart", func() bool { return exists(restart) })
}

func TestAFailedVersionIsTriedAgainMuchLater(t *testing.T) {
	u := newTestUpdater(t, nil)
	u.installerSays(t, "failed v0.2.0")
	if s := u.Status(); s.State != link.UpdateFailed || s.Version != "v0.2.0" {
		t.Errorf("status %+v", s)
	}
	old := time.Now().Add(-link.RetryUpdateAfter - time.Minute)
	if err := os.Chtimes(u.StateFile, old, old); err != nil {
		t.Fatal(err)
	}
	if s := u.Status(); s.State != link.UpdateIdle {
		t.Errorf("status %+v a day later", s)
	}
}

func TestOffersWithWrongSizesAreRefused(t *testing.T) {
	u := newTestUpdater(t, func(http.ResponseWriter, *http.Request) { t.Error("downloaded it") })
	for _, size := range []int64{-1, 0, maxUpdate + 1} {
		u.Offer(t.Context(), link.UpdateOffer{Version: "v0.2.0", Size: size})
	}
	if s := u.Status(); s.State != link.UpdateIdle {
		t.Errorf("status %+v", s)
	}
}
