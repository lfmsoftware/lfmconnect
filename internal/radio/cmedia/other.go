//go:build !linux || !(amd64 || arm64)

// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"errors"
	"log/slog"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

var errSystem = errors.New("radio interface cards need Linux on a 64-bit computer")

// New runs the radio behind a card. It never finds one on this system.
func New(_, _ string, p radio.Profile, set radio.Settings, log *slog.Logger) *Port {
	return newPort(p, set, func() (hardware, error) { return nil, errSystem }, log)
}

// Release releases PTT on a card.
func Release(_, _, _ string, _ radio.Profile) error { return errSystem }
