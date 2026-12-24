// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package lang translates the messages that a control node or the phone core
// shows to people. The code, the logs and the saved audit log are in English,
// and a message is translated only on its way to the person.
//
// The texts of the web pages are in internal/control/web/fi.js, and those of the
// Android app in its strings.xml.
package lang

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Language is a language that messages can be shown in.
type Language string

// The languages.
const (
	English Language = "en"
	Finnish Language = "fi"
)

// Choose picks the first language of an Accept-Language header that LFMconnect
// has. Browsers list the languages in the user's order. Without one it picks
// English.
func Choose(header string) Language {
	for tag := range strings.SplitSeq(header, ",") {
		tag, _, _ = strings.Cut(strings.TrimSpace(tag), ";")
		tag, _, _ = strings.Cut(strings.ToLower(tag), "-")
		if l := Language(tag); l == English || l == Finnish {
			return l
		}
	}
	return English
}

// Text translates a message. The message may start with a capital letter and
// end with a full stop, or not. One that is not in the list stays in English.
func (l Language) Text(message string) string {
	if l != Finnish {
		return message
	}
	return messages.translate(message)
}

// Event translates what was done, and the details, of an entry in the audit log.
func (l Language) Event(action, detail string) (string, string) {
	if l != Finnish {
		return action, detail
	}
	if d, ok := details[action]; ok {
		detail = d.translate(detail)
	}
	return actions.translate(action), detail
}

// A list holds translations. In the texts, {} stands for something that is
// copied, such as a name, and {t} for a message that is translated too.
type list struct {
	fixed    map[string]string
	patterns []pattern
	parts    *list // translates what {t} stands for
}

type pattern struct {
	english *regexp.Regexp
	finnish []string // the pieces between the values
	message []bool   // which of the values are messages
}

var gap = regexp.MustCompile(`\{t?\}`)

// newList takes English and Finnish texts in turn. The first pattern that fits
// wins. parts can be nil when the list translates its own parts.
func newList(parts *list, texts ...string) *list {
	l := &list{fixed: map[string]string{}, parts: parts}
	if parts == nil {
		l.parts = l
	}
	for i := 0; i < len(texts); i += 2 {
		english, finnish := texts[i], texts[i+1]
		gaps := gap.FindAllString(english, -1)
		if len(gaps) == 0 {
			l.fixed[english] = finnish
			continue
		}
		p := pattern{finnish: gap.Split(finnish, -1)}
		expr := "(?s)^"
		for n, piece := range gap.Split(english, -1) {
			if n > 0 {
				expr += "(.+)"
				p.message = append(p.message, gaps[n-1] == "{t}")
			}
			expr += regexp.QuoteMeta(piece)
		}
		p.english = regexp.MustCompile(expr + "$")
		l.patterns = append(l.patterns, p)
	}
	return l
}

func (l *list) translate(message string) string {
	text, stop := strings.CutSuffix(message, ".")
	first, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToLower(first)) + text[size:]
	out, ok := l.find(text)
	if !ok {
		return message
	}
	if unicode.IsUpper(first) {
		f, n := utf8.DecodeRuneInString(out)
		out = string(unicode.ToUpper(f)) + out[n:]
	}
	if stop {
		out += "."
	}
	return out
}

func (l *list) find(text string) (string, bool) {
	if out, ok := l.fixed[text]; ok {
		return out, true
	}
	for _, p := range l.patterns {
		values := p.english.FindStringSubmatch(text)
		if values == nil {
			continue
		}
		out := p.finnish[0]
		for i, v := range values[1:] {
			if p.message[i] {
				v = l.parts.translate(v)
			}
			out += v + p.finnish[i+1]
		}
		return out, true
	}
	return "", false
}
