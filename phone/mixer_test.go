// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package phone

import (
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/pion/opus"
	"github.com/pion/rtp"
)

// tonePackets returns n packets of a 440 Hz tone at 0.3 of full scale.
func tonePackets(t *testing.T, n int, first uint16) []*rtp.Packet {
	t.Helper()
	enc, err := opus.NewEncoder(opus.WithBitrate(voiceBitrate))
	if err != nil {
		t.Fatal(err)
	}
	var ps []*rtp.Packet
	for i := range n {
		pcm := make([]float32, frameSamples)
		for j := range pcm {
			pcm[j] = float32(0.3 * math.Sin(2*math.Pi*440*float64(i*frameSamples+j)/sampleRate))
		}
		b := make([]byte, 1500)
		size, err := enc.EncodeFloat32(pcm, b)
		if err != nil {
			t.Fatal(err)
		}
		ps = append(ps, &rtp.Packet{
			Header:  rtp.Header{SequenceNumber: first + uint16(i), Marker: i == 0}, //nolint:gosec // small
			Payload: b[:size],
		})
	}
	return ps
}

func rms(pcm []byte) float64 {
	sum := 0.0
	for i := 0; i+1 < len(pcm); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) //nolint:gosec // that is the format
		sum += v * v
	}
	return math.Sqrt(sum / float64(max(1, len(pcm)/2)))
}

func readAll(m *mixer) []byte {
	var all []byte
	for {
		f := m.read()
		if f == nil {
			return all
		}
		all = append(all, f...)
	}
}

// A tone at 0.3 of full scale has an RMS value of about 6950.
func wantTone(t *testing.T, pcm []byte, level float64) {
	t.Helper()
	if got := rms(pcm); got < level*0.8 || got > level*1.2 {
		t.Errorf("level %.0f, want about %.0f", got, level)
	}
}

func TestMixerPlaysACall(t *testing.T) {
	m := newMixer()
	if m.wait(0) || m.read() != nil {
		t.Fatal("an empty mixer has something to play")
	}
	for _, p := range tonePackets(t, 8, 65533) { // the numbers wrap around
		m.push("a", p)
	}
	if !m.wait(0) {
		t.Fatal("nothing to play")
	}
	pcm := readAll(m)
	wantTone(t, pcm[2*1920:8*1920], 6950)
	if frames := len(pcm) / 1920; frames != 8+maxConceal+quietFrames {
		t.Errorf("played %d frames", frames)
	}
}

func TestMixerSurvivesLossAndReordering(t *testing.T) {
	m := newMixer()
	ps := tonePackets(t, 12, 100)
	ps[4], ps[5] = ps[5], ps[4]
	for i, p := range ps {
		if i != 8 {
			m.push("a", p)
		}
	}
	m.players["a"].depth = maxDepth // keep all of them
	m.players["a"].since = time.Now().Add(-time.Second)
	pcm := readAll(m)
	wantTone(t, pcm[2*1920:12*1920], 6950)
	if frames := len(pcm) / 1920; frames != 12+maxConceal+quietFrames {
		t.Errorf("played %d frames", frames)
	}
}

func TestMixerCatchesUpAfterAPause(t *testing.T) {
	m := newMixer()
	for _, p := range tonePackets(t, 60, 0) { // more than a second at once
		m.push("a", p)
	}
	if m.read() == nil {
		t.Fatal("nothing played")
	}
	if left := len(m.players["a"].waiting); left > minDepth+spare {
		t.Errorf("%d packets of delay are left", left)
	}
}

func TestMixerWaitsLongerOnABadNetwork(t *testing.T) {
	m := newMixer()
	ps := tonePackets(t, 20, 0)
	for _, p := range ps[:5] {
		m.push("a", p)
	}
	readAll(m) // runs dry in the middle of the call
	for _, p := range ps[5:8] {
		m.push("a", p)
	}
	if d := m.players["a"].depth; d <= minDepth {
		t.Errorf("depth is still %d", d)
	}
}

func TestMixerVolumeAndMute(t *testing.T) {
	m := newMixer()
	m.setVolume("a", 50)
	for _, tg := range []string{"a", "b"} {
		for _, p := range tonePackets(t, 8, 0) {
			m.push(tg, p)
		}
	}
	for range 3 {
		m.read()
	}
	wantTone(t, m.read(), 6950*1.5)
	m.mute(true)
	if got := rms(m.read()); got != 0 {
		t.Errorf("muted, but the level is %.0f", got)
	}
}

func TestMixerSilentTalkgroup(t *testing.T) {
	m := newMixer()
	m.setVolume("a", 0)
	ps := tonePackets(t, 16, 0)
	for _, p := range ps[:8] {
		m.push("a", p)
	}
	if m.wait(0) {
		t.Error("a silent talkgroup starts the loudspeaker")
	}
	// It is heard again from the middle of a call.
	m.setVolume("a", 100)
	for _, p := range ps[8:] {
		m.push("a", p)
	}
	if !m.wait(0) {
		t.Fatal("the talkgroup is still silent")
	}
	for range 3 {
		m.read()
	}
	wantTone(t, m.read(), 6950)
}

func TestWebAddress(t *testing.T) {
	for in, want := range map[string]string{
		"radio.example.com":             "https://radio.example.com",
		" https://Radio.example.com/x ": "https://radio.example.com",
		"radio.example.com:8443":        "https://radio.example.com:8443",
		"http://radio.example.com":      "",
		"https://a:b@radio.example.com": "",
		"":                              "",
	} {
		got, err := webAddress(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("webAddress(%q) = %q, %v", in, got, err)
		}
	}
}
