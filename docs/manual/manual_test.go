// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package manual checks that the technical manual still matches the code.
package manual

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const manual = "technical-manual.md"

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // only files of this repository
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// source joins the Go files of a folder, without its tests.
func source(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("../..", dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			all.WriteString(read(t, f))
		}
	}
	return all.String()
}

// TestManualNamesEverything fails when something new in the code is missing
// from the manual.
func TestManualNamesEverything(t *testing.T) {
	text := read(t, manual)
	programs := source(t, "cmd/lfm-control") + source(t, "cmd/lfm-node")
	changes := regexp.MustCompile(`(?s)type Change struct \{.*?\n\}`).FindString(source(t, "internal/store"))
	for _, c := range []struct{ what, code, pattern, format string }{
		{"setting", programs, `"(LFM_[A-Z_]+)"`, "`%`"},
		{"flag of lfm-control", programs, `= setting\("([a-z-]+)"`, "`-%`"},
		{"flag", programs, `flag\.\w+\("([a-z-]+)"`, "`-%`"},
		{"web request", source(t, "internal/control"), `"((?:GET|POST) /[^"]*)"`, "`%`"},
		{"radio node request", source(t, "internal/link"), `Path\s+= "([^"]+)"`, " %`"},
		{"kind of change", changes, `json:"(\w+),`, "`%`"},
	} {
		found := regexp.MustCompile(c.pattern).FindAllStringSubmatch(c.code, -1)
		if len(found) == 0 {
			t.Errorf("found no %s in the code; this test needs an update", c.what)
		}
		for _, m := range found {
			if !strings.Contains(text, strings.ReplaceAll(c.format, "%", m[1])) {
				t.Errorf("the manual does not mention the %s %s", c.what, m[1])
			}
		}
	}
}

// TestTimesAndLimits compares the table of fixed values with the code.
func TestTimesAndLimits(t *testing.T) {
	rows := regexp.MustCompile("(?m)^\\| ([^|]+) \\| [^|]+ \\| `([^`]+\\.go)` \\| `([^`]+)` \\|$").
		FindAllStringSubmatch(read(t, manual), -1)
	if len(rows) == 0 {
		t.Fatal("found no table of times and limits")
	}
	for _, r := range rows {
		want := `(?m)^\s*(const )?` + strings.ReplaceAll(regexp.QuoteMeta(r[3]), " = ", `\s+= `) + `(\s*//.*)?$`
		if !regexp.MustCompile(want).MatchString(read(t, filepath.Join("../..", r[2]))) {
			t.Errorf("%s: %s no longer has %q", r[1], r[2], r[3])
		}
	}
}

// TestPDFHasTheSameVersion fails when only one of the two got a new version.
func TestPDFHasTheSameVersion(t *testing.T) {
	m := regexp.MustCompile(`(?m)^Version ([0-9.]+) `).FindStringSubmatch(read(t, manual))
	if m == nil {
		t.Fatal("the manual has no version")
	}
	if _, err := os.Stat("pdf/LFMconnect technical manual v" + m[1] + ".pdf"); err != nil {
		t.Error(err)
	}
}
