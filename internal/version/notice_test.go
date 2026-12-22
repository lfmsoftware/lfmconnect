// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package version

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const top = "../.."

// These cannot have the lines, or have their own notice. The Android app and
// the documents are looked after separately.
var (
	noLinesEndings = []string{".asc", ".json", ".md", ".png", ".svg", ".webmanifest"}
	noLinesFiles   = []string{"LICENSE", "android/gradlew", "android/gradlew.bat", "android/signing-certificate.sha256", "deploy/node/image/update-key.sha256", "go.mod", "go.sum"}
	noLinesFolders = []string{"android/gradle/", "docs/"}
)

func TestFilesNameTheCopyrightHolderAndTheLicence(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "git", "-C", top, "ls-files").Output()
	if err != nil {
		t.Skip("needs git and the repository: ", err)
	}
	checked := 0
	for _, file := range strings.Fields(string(out)) {
		in := func(folder string) bool { return strings.HasPrefix(file, folder) }
		if slices.Contains(noLinesEndings, filepath.Ext(file)) || slices.Contains(noLinesFiles, file) ||
			slices.ContainsFunc(noLinesFolders, in) && filepath.Ext(file) != ".go" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(top, file)) //nolint:gosec // only files of this repository
		if os.IsNotExist(err) {
			continue // deleted, but not committed yet
		}
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.SplitN(string(b), "\n", 6)
		start := strings.Join(lines[:min(5, len(lines))], "\n")
		if !strings.Contains(start, "SPDX-FileCopyrightText: © ") ||
			!strings.Contains(start, "SPDX-License-Identifier: GPL-2.0-or-later") {
			t.Errorf("%s does not start with the copyright and licence lines, see CONTRIBUTING.md", file)
		}
		checked++
	}
	if checked < 50 {
		t.Errorf("only %d files were checked", checked)
	}
}

func TestWebPagesShowTheNotice(t *testing.T) {
	pages, err := filepath.Glob(filepath.Join(top, "internal/control/web/*.html"))
	if err != nil || len(pages) == 0 {
		t.Fatal("no web pages found: ", err)
	}
	for _, page := range pages {
		b, err := os.ReadFile(page) //nolint:gosec // only files of this repository
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), Copyright+" · GPLv2 or later") {
			t.Errorf("%s does not show the copyright notice", page)
		}
	}
}
