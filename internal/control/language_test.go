// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package control

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var spaces = regexp.MustCompile(`\s+`)

func webFile(t *testing.T, name string) string {
	t.Helper()
	b, err := webFiles.ReadFile("web/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// fixedTexts returns the texts of a page that lang.js translates.
func fixedTexts(page string) []string {
	_, body, _ := strings.Cut(page, "<body")
	// Commands, and the GPL notice, stay as they are.
	body = regexp.MustCompile(`(?s)<code[^>]*>.*?</code>|<p lang="en">.*?</p>`).ReplaceAllString(body, "<code>")
	var texts []string
	for _, m := range regexp.MustCompile(`>([^<]+)|\b(?:title|placeholder|alt|aria-label)="([^"]*)"`).FindAllStringSubmatch(body, -1) {
		texts = append(texts, strings.TrimSpace(spaces.ReplaceAllString(html.UnescapeString(m[1]+m[2]), " ")))
	}
	return texts
}

// programTexts returns the texts given to T in a program: T('text') and
// T`text ${value}`, which becomes "text {1}".
func programTexts(code string) []string {
	var texts []string
	for _, m := range regexp.MustCompile(`\bT\('([^']*)'\)`).FindAllStringSubmatch(code, -1) {
		texts = append(texts, m[1])
	}
	for _, at := range regexp.MustCompile("\\bT`").FindAllStringIndex(code, -1) {
		text, _ := template(code[at[1]:])
		texts = append(texts, text)
	}
	return texts
}

// template reads a template up to its last backtick, and returns its text and
// length.
func template(code string) (string, int) {
	var text strings.Builder
	values := 0
	for i := 0; i < len(code); i++ {
		switch {
		case code[i] == '`':
			return text.String(), i + 1
		case strings.HasPrefix(code[i:], "${"):
			values++
			text.WriteString("{" + string(rune('0'+values)) + "}")
			for depth, j := 1, i+2; ; j++ {
				switch code[j] {
				case '`':
					_, n := template(code[j+1:])
					j += n
				case '{':
					depth++
				case '}':
					depth--
				}
				if depth == 0 {
					i = j
					break
				}
			}
		default:
			text.WriteByte(code[i])
		}
	}
	return text.String(), len(code)
}

func TestWebTextsHaveFinnish(t *testing.T) {
	_, body, _ := strings.Cut(webFile(t, "fi.js"), "export const fi = ")
	body = strings.Replace(strings.TrimSuffix(strings.TrimSpace(body), ";"), ",\n}", "\n}", 1)
	var finnish map[string]string
	if err := json.Unmarshal([]byte(body), &finnish); err != nil {
		t.Fatal("fi.js: ", err)
	}
	used := []string{
		// Set in makeTile, and translated by translate.
		"Volume", "Radios", "No radios", "Dispatcher terminals", "Ctrl+click on the panel does the same",
	}
	for _, page := range []string{"index.html", "setup.html", "offline.html"} {
		used = append(used, fixedTexts(webFile(t, page))...)
	}
	files, err := webFiles.ReadDir("web")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".js") && f.Name() != "lang.js" {
			used = append(used, programTexts(webFile(t, f.Name()))...)
		}
	}
	same := []string{"", "LFMconnect", "RHA68", "https://github.com/lfmsoftware/lfmconnect"}
	for _, text := range used {
		if finnish[text] == "" && !slices.Contains(same, text) {
			t.Errorf("fi.js has no Finnish for %q", text)
		}
	}
	values := regexp.MustCompile(`\{\d\}`)
	for english, text := range finnish {
		if !slices.Contains(used, english) {
			t.Errorf("fi.js has a text that is not in use: %q", english)
		}
		a, b := values.FindAllString(english, -1), values.FindAllString(text, -1)
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, b) {
			t.Errorf("fi.js: %q and %q have different values", english, text)
		}
	}
}

func TestMessagesComeInTheUsersLanguage(t *testing.T) {
	s, _ := startServer(t)
	for language, want := range map[string]string{
		"fi-FI,en;q=0.5": "Kirjaudu ensin sisään.", "en": "Sign in first.", "": "Sign in first.",
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/admin", nil)
		r.Header.Set("Accept-Language", language)
		w := httptest.NewRecorder()
		s.webHandler().ServeHTTP(w, r)
		var answer struct{ Error string }
		if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil || answer.Error != want {
			t.Errorf("%q got %q, want %q", language, answer.Error, want)
		}
	}
}

func TestManagementInFinnish(t *testing.T) {
	s := startParrot(t)
	s.audit("anna", "started talking", "Test")
	overview := func(language string) string {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/admin", nil)
		w := httptest.NewRecorder()
		w.Header().Set("Content-Language", language)
		s.adminOverview(w, r, s.store.State().Users["chief"])
		return w.Body.String()
	}
	finnish := []string{"aloitti puheen", "vapaaehtoinen pelastuspalvelu", "Simuloitu radio", "Muu"}
	eventually(t, "the event is saved", func() bool { return strings.Contains(overview("en"), "started talking") })
	got := overview("fi")
	for _, text := range finnish {
		if !strings.Contains(got, text) {
			t.Errorf("%q is missing", text)
		}
	}
	// The shared lists and the saved log must stay in English.
	got = overview("en")
	for _, text := range finnish {
		if strings.Contains(got, text) {
			t.Errorf("%q came in English", text)
		}
	}
}

func TestADispatcherCanChangeTheLanguage(t *testing.T) {
	s := startParrot(t)
	anna := dialDispatcher(t, s, "anna")
	for language, name := range map[string]string{"fi": "Papukaija", "en": parrotName} {
		anna.send(map[string]any{"language": language})
		eventually(t, "the parrot is called "+name, func() bool {
			x := anna.talkgroup().Terminals
			return len(x) == 2 && slices.ContainsFunc(x, func(v viewTerminal) bool { return v.Name == name })
		})
	}
}

func TestAPhoneGetsItsLanguage(t *testing.T) {
	s, _ := startServer(t)
	addDispatcher(t, s, "anna")
	p := newPhone(t, s, "anna")
	p.SetLanguage("fi")
	err := p.Login("anna", "wrong password", "", "Test phone")
	if err == nil || !strings.HasPrefix(err.Error(), "Nimi, salasana") {
		t.Errorf("got %v", err)
	}
	p.SetChannel("no such radio", 1)
	eventually(t, "the refusal is in Finnish", p.is(func() bool {
		return slices.Contains(p.refusals, "sinulla ei ole oikeutta vaihtaa tämän radion kanavaa")
	}))
}
