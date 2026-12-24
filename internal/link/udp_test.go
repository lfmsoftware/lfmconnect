// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"
)

func paths(t *testing.T) (node, control *Path) {
	t.Helper()
	m := NewMedia(1)
	node, err := NewPath(m, false)
	if err != nil {
		t.Fatal(err)
	}
	if control, err = NewPath(m, true); err != nil {
		t.Fatal(err)
	}
	return node, control
}

func TestPacketsCrossThePath(t *testing.T) {
	node, control := paths(t)
	want := Packet{Tick: 7, Beat: 1 << 40, Spurt: 1<<63 + 5, Audio: &Audio{Seq: 9, Opus: []byte("new"), Earlier: []byte("old")}}
	b := control.Seal(want)
	if id, ok := PathID(b); !ok || !bytes.Equal(id[:], node.id) {
		t.Error("the path's ID cannot be read")
	}
	got, newest, err := node.Open(b)
	if err != nil || !newest {
		t.Fatal(newest, err)
	}
	if got.Tick != want.Tick || got.Beat != want.Beat || got.Spurt != want.Spurt || got.Audio.Seq != 9 ||
		string(got.Audio.Opus) != "new" || string(got.Audio.Earlier) != "old" {
		t.Errorf("got %+v", got)
	}
}

func TestPathRefusesFalsePackets(t *testing.T) {
	node, control := paths(t)
	first, second := node.Seal(Packet{Tick: 1}), node.Seal(Packet{Tick: 2})
	if _, _, err := node.Open(first); err == nil {
		t.Error("accepted its own packet")
	}
	for i := range first {
		bad := bytes.Clone(first)
		bad[i] ^= 1
		if _, _, err := control.Open(bad); err == nil {
			t.Errorf("accepted a packet with a change in byte %d", i)
		}
	}
	if !control.Heard().IsZero() {
		t.Error("false packets count as heard")
	}
	if _, newest, err := control.Open(second); err != nil || !newest {
		t.Error(newest, err)
	}
	if _, newest, err := control.Open(first); err != nil || newest {
		t.Error("an overtaken packet:", newest, err)
	}
	for _, b := range [][]byte{first, second} {
		if _, _, err := control.Open(b); err == nil {
			t.Error("accepted a packet twice")
		}
	}
	for range 100 {
		_, _, _ = control.Open(node.Seal(Packet{Tick: 3}))
	}
	if _, _, err := control.Open(first); err == nil {
		t.Error("accepted a very old packet")
	}
}

func TestPathIsUpOnlyInBothDirections(t *testing.T) {
	node, control := paths(t)
	now := time.Now()
	node.now, control.now = func() time.Time { return now }, func() time.Time { return now }
	pass := func(from, to *Path) {
		if _, _, err := to.Open(from.Seal(Packet{Tick: 1})); err != nil {
			t.Fatal(err)
		}
	}
	pass(node, control)
	pass(node, control)
	if control.Up() {
		t.Error("up, although the node has heard nothing")
	}
	pass(control, node)
	if !node.Up() {
		t.Error("not up at the node")
	}
	pass(node, control)
	if !control.Up() {
		t.Error("not up at the control node")
	}
	now = now.Add(PathTimeout)
	if node.Up() || control.Up() {
		t.Error("still up after silence")
	}
}

func TestLargePacketsLeaveOutTheCopyOrGoElsewhere(t *testing.T) {
	node, control := paths(t)
	big := make([]byte, 800)
	p, _, err := control.Open(node.Seal(Packet{Audio: &Audio{Opus: big, Earlier: big}}))
	if err != nil || len(p.Audio.Opus) != 800 || len(p.Audio.Earlier) != 0 {
		t.Error(err)
	}
	if node.Seal(Packet{Audio: &Audio{Opus: make([]byte, 1300)}}) != nil {
		t.Error("sealed a packet that is too large")
	}
}

func FuzzDecodePacket(f *testing.F) {
	f.Add((&Packet{Tick: 1, Audio: &Audio{Opus: []byte("x")}}).Encode())
	f.Fuzz(func(_ *testing.T, b []byte) { _, _ = DecodePacket(b) })
}

// play sends n packets, 20 ms apart and without those in lose, and returns what
// comes out: the packet's number, or -1 for a lost one.
func play(n int, lose ...int) (out []int, latest time.Duration) {
	var (
		f     Framer
		s     Sorter
		start = time.Now()
	)
	for at := time.Duration(0); at < time.Duration(n+5)*20*time.Millisecond; at += 5 * time.Millisecond {
		if i := int(at / (20 * time.Millisecond)); at%(20*time.Millisecond) == 0 && i < n {
			a := f.Next(1, []byte(fmt.Sprint(i)))
			if !slices.Contains(lose, i) {
				s.Push(1, a)
			}
		}
		for {
			b, ok := s.Pop(start.Add(at))
			if !ok {
				break
			}
			i := -1
			if b != nil {
				_, _ = fmt.Sscan(string(b), &i)
				latest = max(latest, at-time.Duration(i)*20*time.Millisecond)
			}
			out = append(out, i)
		}
	}
	return out, latest
}

func TestSpeechSurvivesLosses(t *testing.T) {
	for _, c := range []struct {
		lose []int
		want []int
		late time.Duration
	}{
		{nil, []int{0, 1, 2, 3, 4, 5, 6, 7}, 0},
		{[]int{3}, []int{0, 1, 2, 3, 4, 5, 6, 7}, 40 * time.Millisecond},
		{[]int{0}, []int{0, 1, 2, 3, 4, 5, 6, 7}, 40 * time.Millisecond},
		{[]int{3, 4}, []int{0, 1, 2, 3, 4, 5, 6, 7}, 40 * time.Millisecond},
		{[]int{2, 4}, []int{0, 1, -1, 3, 4, 5, 6, 7}, 60 * time.Millisecond},
		{[]int{1, 2, 3, 4, 5, 6}, []int{0, -1, -1, -1, 5, -1, 7}, 90 * time.Millisecond},
	} {
		got, late := play(8, c.lose...)
		if !slices.Equal(got, c.want) || late > c.late {
			t.Errorf("without %v: got %v, up to %v late", c.lose, got, late)
		}
	}
}

func TestSorterDropsRepeatsAndStartsAgain(t *testing.T) {
	var s Sorter
	now := time.Now()
	s.Push(1, &Audio{Seq: 0, Opus: []byte("a")})
	s.Push(1, &Audio{Seq: 0, Opus: []byte("a")})
	s.Push(1, &Audio{Seq: 2, Opus: []byte("c")})
	s.Push(1, &Audio{Seq: 1, Opus: []byte("b")})
	var got string
	for b, ok := s.Pop(now); ok; b, ok = s.Pop(now) {
		got += string(b)
	}
	s.Push(9, &Audio{Seq: 0, Opus: []byte("x")})
	if b, _ := s.Pop(now); got != "abc" || string(b) != "x" {
		t.Errorf("got %q, then %q", got, b)
	}
}
