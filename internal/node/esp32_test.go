// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// The radio node on an ESP32-S3 is a program of its own, in C. These tests give
// its core and this package the same input, and both must do the same.

type esp32Core struct {
	t   *testing.T
	in  io.Writer
	out *bufio.Reader
}

func newESP32Core(t *testing.T) *esp32Core {
	t.Helper()
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("needs a C compiler: ", err)
	}
	const dir = "../../firmware/esp32-s3"
	files, err := filepath.Glob(dir + "/core/*.c")
	if err != nil || len(files) == 0 {
		t.Fatal("no source files", err)
	}
	program := filepath.Join(t.TempDir(), "core")
	args := []string{
		"-std=gnu17", "-Wall", "-Wextra", "-Wconversion", "-Werror", "-g", "-O1",
		"-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-I" + dir + "/core/include", "-o", program, dir + "/test/host.c",
	}
	if b, err := exec.CommandContext(t.Context(), cc, append(args, files...)...).CombinedOutput(); err != nil { //nolint:gosec // our own files
		t.Fatalf("%v\n%s", err, b)
	}
	cmd := exec.Command(program) //nolint:gosec,noctx // built above; it ends when its input does
	var problems strings.Builder
	cmd.Stderr = &problems
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = in.Close()
		if err := cmd.Wait(); err != nil {
			t.Errorf("the C core: %v\n%s", err, problems.String())
		}
	})
	return &esp32Core{t, in, bufio.NewReader(out)}
}

func (c *esp32Core) do(format string, a ...any) string {
	c.t.Helper()
	line := fmt.Sprintf(format, a...)
	if _, err := io.WriteString(c.in, line+"\n"); err != nil {
		c.t.Fatal(line, err)
	}
	s, err := c.out.ReadString('\n')
	if err != nil {
		c.t.Fatalf("no answer to %.200q: %v", line, err)
	}
	return strings.TrimSuffix(s, "\n")
}

// losablePort is a card that can be lost.
type losablePort struct {
	radio.Port
	ok, ptt bool
}

func (p *losablePort) PTT() bool { return p.ptt }
func (p *losablePort) SetPTT(on bool) error {
	p.ptt = on && p.ok
	if !p.ok {
		return radio.ErrDeviceLost
	}
	return nil
}

func TestESP32KeyerFollowsTheSameRules(t *testing.T) {
	c := newESP32Core(t)
	const maxTX = 3 * time.Second
	keyed, cut := 0, 0
	for seed := range uint64(60) {
		r := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // repeatable
		start := time.Unix(1_800_000_000, 0)
		now := start
		ms := func() int64 { return now.Sub(start).Milliseconds() + 1_000_000 }
		port := &losablePort{ok: true}
		k := newKeyer(port, maxTX, slog.New(slog.DiscardHandler))
		k.now = func() time.Time { return now }
		var timedOut uint64
		k.onTimeout = func(s uint64) { timedOut = s; cut++ }
		c.do("K%d", maxTX.Milliseconds())
		var spurt, n uint64
		linkOK, cardTalks, noticed := true, true, false
		card := func() int {
			if port.ok {
				return 1
			}
			return 0
		}
		for step := range 2000 {
			now = now.Add(time.Duration(r.IntN(40)) * time.Millisecond)
			var got, what string
			timedOut = 0
			switch x := r.IntN(100); {
			case x < 25:
				if cardTalks {
					k.frame()
					got = c.do("F%d", ms())
				} else {
					continue
				}
			case x < 40:
				k.nextTick()
				got = c.do("T%d", ms())
			case x < 65:
				if !linkOK {
					continue
				}
				n++
				b := link.Beat{Tick: k.tick, Spurt: spurt, N: n}
				switch r.IntN(12) {
				case 0: // overtaken
					b.N -= min(b.N, r.Uint64N(4))
				case 1: // an old tick
					b.Tick -= min(b.Tick, r.Uint64N(40))
				case 2: // a tick that was never sent
					b.Tick += 3
				case 3: // an old control node
					b.N = 0
				}
				k.beat(b)
				got = c.do("B%d %d %d %d %d", b.Tick, b.Spurt, b.N, card(), ms())
				what = fmt.Sprintf("%+v", b)
			case x < 93:
				k.check()
				got = c.do("C%d %d", card(), ms())
				noticed = true
			case x < 96:
				spurt = r.Uint64N(4) * uint64(step+1)
				continue
			case x == 96:
				k.drop()
				got = c.do("L%d", ms())
				n = 0
			case x == 97 && r.IntN(4) == 0:
				// New settings: a new keyer for the same transmitter in Go.
				k.drop()
				fresh := newKeyer(port, maxTX, k.log)
				fresh.now, fresh.onTimeout, fresh.air = k.now, k.onTimeout, k.air
				fresh.tick, fresh.sentAt, fresh.heard = k.tick, k.sentAt, k.heard
				k = fresh
				got = c.do("M%d %d", maxTX.Milliseconds(), ms())
				n = 0
			case x == 97:
				linkOK = !linkOK || r.IntN(3) > 0
				continue
			case x == 98:
				cardTalks = !cardTalks || r.IntN(3) > 0
				continue
			default:
				// A card stays away for much longer than the time between
				// two checks.
				if !port.ok && noticed {
					port.ok = true
				} else if port.ok && r.IntN(3) == 0 {
					port.ok, port.ptt, noticed = false, false, false
				}
				continue
			}
			if k.spurt != 0 {
				keyed++
			}
			if want := fmt.Sprintf("%d %d %d", k.spurt, k.tick, timedOut); got != want {
				t.Fatalf("seed %d, step %d %s: C has %q, Go has %q (spurt, tick, timed out)", seed, step, what, got, want)
			}
		}
	}
	if keyed < 1000 || cut < 10 {
		t.Errorf("the test hardly transmitted: %d steps, %d time-outs", keyed, cut)
	}
}

func TestESP32RestsAfterTheSameTimeOnTheAir(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(8, 8)) //nolint:gosec // repeatable
	const maxTX = 2 * time.Minute
	start := time.Unix(1_800_000_000, 0)
	now := start
	k := newKeyer(&losablePort{ok: true}, maxTX, slog.New(slog.DiscardHandler))
	k.now = func() time.Time { return now }
	var timedOut uint64
	k.onTimeout = func(s uint64) { timedOut = s }
	c.do("K%d", maxTX.Milliseconds())
	spurt, onAir, pause, rested := uint64(1), time.Duration(0), 0, 0
	for step := range 40_000 { // over two hours
		d := time.Duration(100+r.IntN(200)) * time.Millisecond
		now = now.Add(d)
		ms := now.Sub(start).Milliseconds() + 1_000_000
		if k.spurt != 0 {
			onAir += d
		}
		timedOut = 0
		k.frame()
		c.do("F%d", ms)
		k.nextTick()
		c.do("T%d", ms)
		b := link.Beat{Tick: k.tick, Spurt: spurt, N: uint64(step + 1)} //nolint:gosec // small
		if pause > 0 {
			pause--
			b.Spurt = 0
		}
		k.beat(b)
		c.do("B%d %d %d 1 %d", b.Tick, b.Spurt, b.N, ms)
		k.check()
		if got, want := c.do("C1 %d", ms), fmt.Sprintf("%d %d %d", k.spurt, k.tick, timedOut); got != want {
			t.Fatalf("step %d: C has %q, Go has %q (spurt, tick, timed out)", step, got, want)
		}
		if k.air.resting {
			rested++
		}
		// Another call at once after a cut, and a short pause now and then.
		if timedOut != 0 {
			spurt++
		} else if r.IntN(400) == 0 {
			spurt++
			pause = r.IntN(10)
		}
	}
	if share := float64(onAir) / float64(now.Sub(start)); rested == 0 || share > 0.62 {
		t.Errorf("on the air for %.2f of the time, resting in %d steps", share, rested)
	}
}

func dash(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func random(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32() & 0xff)
	}
	return b
}

func TestESP32PacketsAreTheSame(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(2, 2)) //nolint:gosec // repeatable
	describe := func(p link.Packet) string {
		s := fmt.Sprintf("%d %d %d", p.Tick, p.Beat, p.Spurt)
		if p.Audio != nil {
			s += fmt.Sprintf(" %d %s %s", p.Audio.Seq, dash(p.Audio.Opus), dash(p.Audio.Earlier))
		}
		return s
	}
	for range 3000 {
		p := link.Packet{Tick: r.Uint64() >> r.IntN(64), Beat: r.Uint64() >> r.IntN(64), Spurt: r.Uint64() >> r.IntN(64)}
		seq, speech, earlier := uint32(0), []byte(nil), []byte(nil)
		if r.IntN(2) == 0 {
			seq, speech, earlier = r.Uint32()>>r.IntN(32), random(r, 1+r.IntN(300)), random(r, r.IntN(300))
			p.Audio = &link.Audio{Seq: seq, Opus: speech, Earlier: earlier}
		}
		sent := p.Encode()[1:]
		if got := c.do("E0 %d %d %d %d %s %s", p.Tick, p.Beat, p.Spurt, seq, dash(speech), dash(earlier)); got != hex.EncodeToString(sent) {
			t.Fatalf("C encodes %s as %s, Go as %x", describe(p), got, sent)
		}
		// Damage every other packet.
		if r.IntN(2) == 0 {
			sent = sent[:r.IntN(len(sent)+1)]
			for range r.IntN(3) {
				if len(sent) > 0 {
					sent[r.IntN(len(sent))] = byte(r.Uint32() & 0xff)
				}
			}
		}
		want := "bad"
		if q, err := link.DecodePacket(append([]byte{link.PacketMark}, sent...)); err == nil {
			want = fmt.Sprintf("%d %s", sent[0]&1, describe(q))
		}
		if got := c.do("D %s", dash(sent)); got != want {
			t.Fatalf("%x: C reads %q, Go reads %q", sent, got, want)
		}
	}
}

func TestESP32SpeechIsSortedTheSameWay(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(3, 3)) //nolint:gosec // repeatable
	var framer link.Framer
	var sorter link.Sorter
	now := time.Unix(1_800_000_000, 0)
	type coming struct {
		at    time.Time
		spurt uint64
		a     *link.Audio
	}
	lost, played := 0, 0
	for spurt := uint64(1); spurt <= 40; spurt++ {
		var way []coming
		loss, jitter := r.IntN(50), 1+r.IntN(90)
		for range 100 {
			now = now.Add(20 * time.Millisecond)
			speech := random(r, 1+r.IntN(100))
			if r.IntN(50) == 0 {
				speech = nil // could not be encoded
			}
			a := framer.Next(spurt, speech)
			got, want := c.do("G%d %s", spurt, dash(speech)), "none"
			if a != nil {
				want = fmt.Sprintf("0 0 0 %d %d %s %s", spurt, a.Seq, dash(a.Opus), dash(a.Earlier))
			}
			if got != want {
				t.Fatalf("C sends %q, Go sends %q", got, want)
			}
			if a != nil && r.IntN(100) >= loss {
				way = append(way, coming{now.Add(time.Duration(r.IntN(jitter)) * time.Millisecond), spurt, a})
			}
			rest := way[:0]
			for _, w := range way {
				if w.at.After(now) {
					rest = append(rest, w)
					continue
				}
				sorter.Push(w.spurt, w.a)
				c.do("S%d %d %s %s", w.spurt, w.a.Seq, dash(w.a.Opus), dash(w.a.Earlier))
			}
			way = rest
			for range 4 {
				for {
					b, ok := sorter.Pop(now)
					want := "nothing"
					if ok {
						want = "lost"
						if b != nil {
							want = dash(b)
							played++
						} else {
							lost++
						}
					}
					if got := c.do("O%d", now.UnixMilli()); got != want {
						t.Fatalf("spurt %d: C plays %q, Go plays %q", spurt, got, want)
					}
					if !ok {
						break
					}
				}
				now = now.Add(5 * time.Millisecond)
			}
			now = now.Add(-20 * time.Millisecond)
		}
	}
	if lost < 50 || played < 2000 {
		t.Errorf("the test proves little: %d lost, %d played", lost, played)
	}
}

func TestESP32RefusesRepeatedPackets(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(4, 4)) //nolint:gosec // repeatable
	seen := map[uint64]bool{}
	var newest uint64
	for range 5000 {
		n := newest + r.Uint64N(6)
		n -= min(n, r.Uint64N(70))
		if r.IntN(200) == 0 {
			n = newest + 60 + r.Uint64N(10)
		}
		// Counters start from 1, and packets that are too old are refused too.
		ok := n > newest || newest-n < 64 && !seen[n] && n > 0
		if n == 0 {
			continue
		}
		want := "0 0"
		if ok {
			want = "1 0"
			if n > newest {
				want = "1 1"
				newest = n
			}
		}
		seen[n] = true
		if got := c.do("W%d", n); got != want {
			t.Fatalf("packet %d after %d: got %q, want %q (accepted, newest)", n, newest, got, want)
		}
	}
}

func TestESP32ReadsEnrolmentCodes(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(5, 5)) //nolint:gosec // repeatable
	for _, address := range []string{"control.example.com:8444", "192.0.2.7:1", "[2001:db8::7]:65535"} {
		e := link.Enrolment{Address: address, CAHash: random(r, 32), NodeID: "node-1", Token: random(r, 32), Expires: 1_800_000_000}
		code := e.String()
		host := strings.Trim(address[:strings.LastIndex(address, ":")], "[]")
		token, _ := json.Marshal(e.Token)
		want := fmt.Sprintf("%s %s node-1 %s 1800000000 %x", host, address[strings.LastIndex(address, ":")+1:], strings.Trim(string(token), `"`), e.CAHash)
		if got := c.do("R %s  ", code); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
		for range 300 {
			b := []byte(code)
			b[r.IntN(len(b))] = byte(33 + r.Uint32()%90)
			c.do("R%s", b[:r.IntN(len(b)+1)]) // must not crash
		}
	}
	for _, bad := range []string{"", "lfm1.", "lfm2.e30", "lfm1.e30", "lfm1.!!!!"} {
		if got := c.do("R%s", bad); got != "bad" {
			t.Errorf("%q was read as %q", bad, got)
		}
	}
}

func TestESP32ReadsJSON(t *testing.T) {
	c := newESP32Core(t)
	b, err := json.Marshal(link.NodeSetup{Radios: []link.RadioSetup{
		{ID: "a", Settings: radio.Settings{Card: "say \"radios\":[{ <&>\n", Profile: "x"}},
		{ID: "b", TalkLimit: 90, Settings: radio.Settings{Card: "esp32-s3", TXLevel: 40, Duplex: true}},
	}, Watch: true})
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for path, want := range map[string]string{
		"radios.#0.settings.card":    `20 "say \"radios\":[{ <&>\u000a"`,
		"radios.#1.id":               `1 "b"`,
		"radios.#1.talkLimit":        "90 0",
		"radios.#0.talkLimit":        "none", // not the one of the next radio
		"radios.#1.settings.txLevel": "40 0",
		"radios.#1.settings.duplex":  "0 1",
		"radios.#2.id":               "none",
		"id":                         "none",
		"watch":                      "0 1",
	} {
		if got := c.do("J %s %s", path, text); got != want {
			t.Errorf("%s: got %s, want %s", path, got, want)
		}
	}
	r := rand.New(rand.NewPCG(6, 6)) //nolint:gosec // repeatable
	for range 3000 {
		b := []byte(text)
		for range 1 + r.IntN(4) {
			b[r.IntN(len(b))] = `{}[]",:\u0a`[r.IntN(11)]
		}
		c.do("J radios.#1.settings.card %s", b[:r.IntN(len(b)+1)]) // must not crash
	}
	if got := c.do("J a %s1%s", strings.Repeat(`{"a":[`, 5000), strings.Repeat(`]}`, 5000)); got != "none" {
		t.Errorf("deep nesting gave %q", got)
	}
}

func TestESP32ReadsTheControlNodesClock(t *testing.T) {
	c := newESP32Core(t)
	r := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // repeatable
	for range 2000 {
		at := time.Unix(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()+r.Int64N(100*365*86400), 0).UTC()
		if got := c.do("H %s", at.Format(http.TimeFormat)); got != fmt.Sprint(at.Unix()) {
			t.Fatalf("%v was read as %s, want %d", at, got, at.Unix())
		}
	}
	for _, bad := range []string{"", "Thu, 01 Jan 1970 00:00:00 GMT", "Thu, 24 Dec 2026 10:57:01 EET", "Thu, 24 anD 2026 10:57:01 GMT"} {
		if got := c.do("H %s", bad); got != "0" {
			t.Errorf("%q was read as %s", bad, got)
		}
	}
}
