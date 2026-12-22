// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/khuopio/lfmconnect/internal/link"
)

const (
	// updateQuiet is how long all radios must be quiet before the node
	// restarts into a new version.
	updateQuiet = 10 * time.Minute
	// updateRate limits the download, in bytes a second, so that it does not
	// disturb the audio on a slow connection.
	updateRate = 500_000
	// maxUpdate is the largest update that a node downloads.
	maxUpdate = 1 << 30
)

// Updater keeps an installed node up to date. It only downloads: a separate
// program of the system checks the signature and installs, because this one has
// no rights to change the system. They talk through files:
//
//	inbox/bundle.raucb   the downloaded update, taken away by the installer
//	inbox/restart        asks for a restart into the installed version
//	inbox/linked         exists while the control node is connected
//	stateFile            "STATE VERSION", written by the installer
type Updater struct {
	// Platform names the kind of image, such as "pc" or "rpi".
	Platform  string
	Inbox     string
	StateFile string
	// Address and Client reach the control node.
	Address string
	Client  *http.Client
	// Busy reports whether any radio transmits or receives.
	Busy func() bool
	// Report tells the control node how it goes.
	Report func(link.UpdateStatus)
	Log    *slog.Logger

	quiet time.Duration // replaces updateQuiet in tests

	mu       sync.Mutex
	fetching string // the version being downloaded
	fetched  string // the version handed to the installer
	last     link.UpdateStatus
}

// Run follows the installer until ctx ends.
func (u *Updater) Run(ctx context.Context) {
	quiet := u.quiet
	if quiet == 0 {
		quiet = updateQuiet
	}
	t := time.NewTicker(min(quiet/2, time.Second))
	defer t.Stop()
	busyAt, asked := time.Now(), false
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if u.Busy() {
			busyAt = time.Now()
		}
		s := u.follow()
		if s.State != link.UpdateReady {
			asked = false
			continue
		}
		if !asked && time.Since(busyAt) >= quiet {
			u.Log.Info("restarting into the new version", "version", s.Version)
			if err := touch(filepath.Join(u.Inbox, "restart")); err != nil {
				u.Log.Error("could not ask for a restart", "error", err)
				continue
			}
			asked = true
		}
	}
}

// Status returns how the update is going.
func (u *Updater) Status() link.UpdateStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status()
}

func (u *Updater) status() link.UpdateStatus {
	if u.fetching != "" {
		return link.UpdateStatus{State: link.UpdateDownloading, Version: u.fetching}
	}
	s := link.UpdateStatus{State: link.UpdateIdle}
	if b, err := os.ReadFile(u.StateFile); err == nil {
		state, version, _ := strings.Cut(strings.TrimSpace(string(b)), " ")
		s = link.UpdateStatus{State: link.UpdateState(state), Version: version}
	}
	if s.State == link.UpdateFailed {
		if info, err := os.Stat(u.StateFile); err == nil && time.Since(info.ModTime()) > link.RetryUpdateAfter {
			return link.UpdateStatus{State: link.UpdateIdle}
		}
	}
	if u.fetched == "" {
		return s
	}
	if s.State == link.UpdateFailed && s.Version == "unknown" {
		s.Version = u.fetched // the installer could not even read it
	}
	if _, err := os.Lstat(filepath.Join(u.Inbox, "bundle.raucb")); err == nil {
		// The installer has not noticed the update yet.
		return link.UpdateStatus{State: link.UpdateInstalling, Version: u.fetched}
	}
	return s
}

func (u *Updater) follow() link.UpdateStatus {
	u.mu.Lock()
	s := u.status()
	changed := s != u.last
	u.last = s
	u.mu.Unlock()
	if changed {
		u.Report(s)
	}
	return s
}

// Linked records that the control node is connected, or not. The installer
// keeps a new version only if it stays connected.
func (u *Updater) Linked(on bool) {
	path := filepath.Join(u.Inbox, "linked")
	var err error
	if on {
		err = touch(path)
	} else if err = os.Remove(path); errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		u.Log.Error("could not record the state of the link", "error", err)
	}
}

// Offer starts downloading a version, unless that or another update is under
// way already.
func (u *Updater) Offer(ctx context.Context, o link.UpdateOffer) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch s := u.status(); s.State {
	case link.UpdateIdle, link.UpdateFailed:
	default:
		return
	}
	if o.Size <= 0 || o.Size > maxUpdate {
		u.Log.Error("refused an update of an impossible size", "size", o.Size)
		return
	}
	u.fetching = o.Version
	go func() {
		err := u.fetch(ctx, o)
		u.mu.Lock()
		u.fetching = ""
		if err == nil {
			u.fetched = o.Version
		}
		u.mu.Unlock()
		if err != nil {
			// The control node offers it again, and the download goes on
			// from where it stopped.
			u.Log.Warn("could not download the update", "version", o.Version, "error", err)
		}
	}()
}

func (u *Updater) fetch(ctx context.Context, o link.UpdateOffer) error {
	// Parts of other versions are useless now.
	part := filepath.Join(u.Inbox, "part-"+filepath.Base(o.Version))
	old, err := filepath.Glob(filepath.Join(u.Inbox, "part-*"))
	if err != nil {
		return err
	}
	for _, p := range old {
		if p != part {
			_ = os.Remove(p)
		}
	}
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // only the base name of the version is used
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	have, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if have > o.Size {
		return errors.Join(errors.New("the earlier part was too long"), os.Remove(part))
	}
	if have < o.Size {
		if err := u.download(ctx, f, have, o); err != nil {
			return err
		}
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return err
	}
	u.Log.Info("downloaded an update", "version", o.Version)
	return os.Rename(part, filepath.Join(u.Inbox, "bundle.raucb"))
}

func (u *Updater) download(ctx context.Context, f *os.File, have int64, o link.UpdateOffer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://"+u.Address+link.UpdatePath+"?platform="+u.Platform+"&version="+o.Version, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	res, err := u.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("the control node answered %s", res.Status)
	}
	started, got := time.Now(), int64(0)
	for {
		n, err := io.CopyN(f, res.Body, 64<<10)
		got += n
		if have+got > o.Size {
			return errors.New("the control node sent too much")
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		ahead := time.Duration(got)*time.Second/updateRate - time.Since(started)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(ahead):
		}
	}
	if have+got != o.Size {
		return errors.New("the download stopped too early")
	}
	return nil
}

func touch(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // a fixed name in the node's own folder
	if err != nil {
		return err
	}
	return f.Close()
}
