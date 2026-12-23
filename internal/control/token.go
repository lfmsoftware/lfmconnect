// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	// tokenWarning is how long before the expiry the warning starts. The server's
	// own lfm-token-check has the same value.
	tokenWarning = 7 * 24 * time.Hour
	// tokenWarnAll is when the warning also goes to every dispatcher.
	tokenWarnAll = 2 * 24 * time.Hour
	tokenRecheck = time.Minute
	// tokenFile is written by lfm-token-check, which runs on the server outside
	// the container. The token itself never comes here.
	tokenFile = "download-token.json"
)

// tokenStatus is what GitHub said about the token that the server uses to
// download new versions.
type tokenStatus struct {
	Refused bool       `json:"refused"`
	Expires *time.Time `json:"expires"` // nil if it never does
}

// tokenProblem is a warning for the cluster managers, and near the end for
// every dispatcher.
type tokenProblem struct {
	Expired bool       `json:"expired"` // or removed
	Expires *time.Time `json:"expires,omitempty"`
	// Replace is true for a cluster manager, who gets the steps to replace it.
	Replace bool `json:"replace"`

	everyone bool
}

// forUser returns what one user gets to see, if anything.
func (p *tokenProblem) forUser(manager bool) *tokenProblem {
	if p == nil || !manager && !p.everyone {
		return nil
	}
	view := *p
	view.Replace = manager
	return &view
}

func (t tokenStatus) problem(now time.Time) *tokenProblem {
	switch {
	case t.Refused:
		return &tokenProblem{Expired: true, everyone: true}
	case t.Expires == nil || t.Expires.Sub(now) > tokenWarning:
		return nil
	default:
		return &tokenProblem{
			Expired: !now.Before(*t.Expires), Expires: t.Expires, everyone: t.Expires.Sub(now) <= tokenWarnAll,
		}
	}
}

// readToken returns an empty status if there is no file: the server then has no
// token, or no lfm-token-check.
func readToken(dir string) (t tokenStatus, err error) {
	b, err := os.ReadFile(filepath.Join(dir, tokenFile)) //nolint:gosec // our own data folder
	if errors.Is(err, fs.ErrNotExist) {
		return t, nil
	}
	if err != nil {
		return t, err
	}
	return t, json.Unmarshal(b, &t)
}

// watchToken keeps the warning about the download token up to date.
func (s *Server) watchToken(ctx context.Context) {
	tick := time.NewTicker(tokenRecheck)
	defer tick.Stop()
	for {
		s.checkToken(time.Now())
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *Server) checkToken(now time.Time) {
	status, err := readToken(s.cfg.Dir)
	if err != nil {
		s.log.Warn("could not read when the download token expires", "error", err)
		return
	}
	was, is := s.token.Load(), status.problem(now)
	if was == nil && is == nil || was != nil && is != nil && was.same(*is) {
		return
	}
	s.token.Store(is)
	if is != nil {
		s.log.Warn("the GitHub token for downloading updates must be replaced", "expired", is.Expired, "expires", is.Expires)
	}
	s.nudgeBrowsers()
}

func (p tokenProblem) same(q tokenProblem) bool {
	if p.Expires == nil || q.Expires == nil {
		return p == q
	}
	return p.Expired == q.Expired && p.everyone == q.everyone && p.Expires.Equal(*q.Expires)
}
