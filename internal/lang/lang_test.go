// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package lang

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestChoose(t *testing.T) {
	for header, want := range map[string]Language{
		"": English, "fi": Finnish, "fi-FI,fi;q=0.9,en;q=0.8": Finnish, "en-GB,fi;q=0.5": English,
		"sv-FI, FI;q=0.9": Finnish, "sv": English, "*": English,
	} {
		if got := Choose(header); got != want {
			t.Errorf("Choose(%q) = %s, want %s", header, got, want)
		}
	}
}

func TestText(t *testing.T) {
	for _, c := range [][2]string{
		{"someone else is talking", "joku muu puhuu"},
		{"The password needs at least 12 characters.", "Salasanassa on oltava vähintään 12 merkkiä."},
		{"Channel 3: choose a modulation.", "Kanava 3: valitse modulaatio."},
		{`"anna" is already in use`, `"anna" on jo käytössä`},
		{"something new.", "something new."},
		{"", ""},
		{"the user needs a name", "käyttäjä tarvitsee nimen"},
		{"the user needs a email", "käyttäjä tarvitsee sähköpostiosoitteen"},
		{"the user needs a phone number", "käyttäjä tarvitsee puhelinnumeron"},
		{"the user needs a cluster handle", "käyttäjä tarvitsee käyttäjätunnuksen"},
	} {
		english, want := c[0], c[1]
		if got := Finnish.Text(english); got != want {
			t.Errorf("%q became %q, want %q", english, got, want)
		}
		if got := English.Text(english); got != english {
			t.Errorf("%q changed to %q in English", english, got)
		}
		if got := Finnish.Text(want); got != want {
			t.Errorf("%q was translated twice, to %q", want, got)
		}
	}
}

func TestEvent(t *testing.T) {
	for _, c := range [][4]string{
		{"signed in", "Web browser from 192.0.2.1", "kirjautui sisään", "Verkkoselain, osoite 192.0.2.1"},
		{"sign-in failed", "anna from 192.0.2.1: right password, wrong one-time code", "kirjautuminen epäonnistui", "anna, osoite 192.0.2.1: oikea salasana, väärä kertakoodi"},
		{"changed access", "anna: operator, RHA68, TEST, authenticator app required", "muutti käyttöoikeuksia", "anna: operaattori, RHA68, TEST, todennussovellus vaaditaan"},
		{"changed talk time limit", "Rescue 1: 60 seconds", "muutti puheaikarajaa", "Rescue 1: 60 sekuntia"},
		// A name is never translated, whatever it looks like.
		{"added radio", "signed in", "lisäsi radion", "signed in"},
	} {
		if action, detail := Finnish.Event(c[0], c[1]); action != c[2] || detail != c[3] {
			t.Errorf("%s, %s became %s, %s", c[0], c[1], action, detail)
		}
		if action, detail := English.Event(c[0], c[1]); action != c[0] || detail != c[1] {
			t.Errorf("%s, %s changed in English", c[0], c[1])
		}
	}
}

// notShown are errors that only go to the log.
var notShown = []string{
	"unknown kind of change: %s",
	"the control node needs a name", "this is only possible on the main control node",
	"the other control node did not accept the sign-in",
	"unreadable message: %w",
	"channel %d is outside 1 to %d",
	"this radio has been removed", "this radio node has been replaced", "the radio's interface has been changed",
	"the enrolment code has been used, replaced or has expired",
	"the audio connection failed", "the connection is stuck", "audio: %w", "unreadable state: %w", "signed out",
	"the sign-in was ended", "the radio node connected again", "setup: %w", "encoding: %w",
	"the user needs a %s", // TestText has all its forms
	"user %s: %w", "the control node has been removed from the cluster", "the main control node is not known",
	"the control node connected again", "the control node did not introduce itself", "another control node has taken over",
	"the connection to the control node is stuck", "the main control node has changed",
	"the configuration comes from another cluster", "the configuration does not have this control node",
	"the cluster's first key is missing", "the copied log is empty", "the copied log belongs to another cluster",
	"the cluster already has a list of control nodes", "the cluster has no list of control nodes yet",
	"speech message is too short", "48 kHz audio: %w", "%s: %w", "short write", "stopped",
}

// TestNothingIsMissing reads the source, so that a new message gets its Finnish
// text in the same change.
func TestNothingIsMissing(t *testing.T) {
	made := regexp.MustCompile(`(?:errors\.New|fmt\.Errorf)\("((?:[^"\\]|\\.)*)"`)
	failed := regexp.MustCompile(`fail\(w, [\w.]+, "((?:[^"\\]|\\.)*)"\)`)
	named := regexp.MustCompile(`\bName: "([^"]*)"|\buse[A-Z]\w+\s+= "([^"]*)"|Problem = "([^"]*)"|\bproblem = "([^"]*)"|\.(?:fail|text|TalkRefused)\("([^"]*)"`)
	action := regexp.MustCompile(`audit\([^"\n]*ID, "([^"]*)"|audit\((?:l\.)?member(?:\(\))?, "([^"]*)"|audit\(nobody, "([^"]*)"|commit\(.*?\}, "([^"]*)"|commit\(.*?, change, "([^"]*)"|action :?= "([^"]*)"|audit\("control:"\+[\w.]+, "([^"]*)"|\}, "((?:un)?blocked user)"|action = [^\n]*, "((?:un)?blocked user)"|audit\(who, "([^"]*)"|audit\(p\.User, "([^"]*)"`)
	names := []string{"DMR", "C4FM", "D-STAR", "AM", "FM, 25 kHz", "FM, 12.5 kHz", "Repeater Builder RIM-Lite", "Repeater Builder RIM-Maxtrac"} // the same in Finnish
	check := func(file string, l *list, patterns ...*regexp.Regexp) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", file)) //nolint:gosec // only files of this repository
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, p := range patterns {
			for _, m := range p.FindAllStringSubmatch(string(b), -1) {
				text := strings.Join(m[1:], "")
				if text == "" || slices.Contains(notShown, text) || slices.Contains(names, text) {
					continue
				}
				found++
				example := regexp.MustCompile(`%[a-z]`).ReplaceAllString(text, "7")
				if l.translate(example) == example {
					t.Errorf("%s: %q has no Finnish text in finnish.go", file, text)
				}
			}
		}
		if found == 0 {
			t.Errorf("found no messages in %s; this test needs an update", file)
		}
	}
	for _, file := range []string{
		"control/admin.go", "control/authenticator.go", "control/setup.go", "control/web.go",
		"control/interfaces.go", "store/state.go", "auth/auth.go", "core/hub.go", "radio/details.go", "radio/settings.go",
		"radio/radio.go", "../phone/client.go", "../phone/session.go", "../phone/nodes.go", "radio/cmedia/scan.go", "radio/cmedia/linux.go",
		"radio/cmedia/port.go", "control/join.go", "control/passkeys.go", "control/pass.go", "control/cluster.go",
		"store/cluster.go", "store/copy.go", "auth/passkey.go", "link/cluster.go",
	} {
		check(file, messages, made, failed, named)
	}
	check("node/manager.go", messages, named)
	check("node/agent.go", messages, regexp.MustCompile(`Problem = false, "([^"]*)"`))
	check("control/browser.go", messages, regexp.MustCompile(`errSlow = errors\.New\("([^"]*)"|return errors\.New\("([^"]*)"`))
	check("control/nodes.go", messages, regexp.MustCompile(`return errors\.New\("([^"]*)"`))
	for _, file := range []string{
		"control/admin.go", "control/authenticator.go", "control/browser.go", "control/interfaces.go", "control/nodes.go",
		"control/setup.go", "control/web.go", "control/join.go", "control/passkeys.go", "control/pass.go", "control/cluster.go",
	} {
		check(file, actions, action)
	}
}
