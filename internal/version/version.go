// SPDX-FileCopyrightText: 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package version reports which build of LFMconnect is running.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// Version is the release version. Release builds set it with
// -ldflags "-X github.com/khuopio/lfmconnect/internal/version.Version=v0.1.0".
var Version = "dev"

// String describes the build in one line, for logs and the -version flag.
func String() string {
	return fmt.Sprintf("%s (commit %s, %s, %s/%s)",
		Version, commit(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

// commit returns the short git commit that the Go toolchain embedded.
func commit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	rev, dirty := "unknown", ""
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
			if len(rev) > 12 {
				rev = rev[:12]
			}
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "+changes"
			}
		}
	}
	return rev + dirty
}
