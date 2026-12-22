// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package node is the radio node: it connects radios to a control node.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/opus"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

const (
	voiceBitrate = 32000
	maxBackoff   = 15 * time.Second
	// maxPacketSamples is the longest Opus packet, 120 ms.
	maxPacketSamples = radio.FrameSamples * 6
)

// Agent runs one radio.
type Agent struct {
	id      *Identity
	radioID string
	port    radio.Port
	caps    radio.Capabilities
	keyer   *keyer
	log     *slog.Logger
	enc     *opus.Encoder

	// out holds messages for the current connection.
	out chan outMessage

	// These belong to the radio loop.
	squelch    bool // open, as the card reports it
	receiving  bool // open, and not caused by our own transmission
	deviceOK   bool
	releasedAt time.Time
	meter      meter
	encoded    []byte

	// looped is when the radio loop last ran, in Unix nanoseconds.
	looped atomic.Int64

	mu    sync.Mutex
	state link.RadioState
	notes []string
}

const (
	// afterTX is how long the squelch of a one-way radio is ignored after a
	// transmission. It may open for a moment when the radio changes over.
	afterTX = 150 * time.Millisecond
	// stuckAfter is when a radio loop that has not run counts as stuck.
	stuckAfter = 2 * time.Second
	keepNotes  = 60
)

type outMessage struct {
	kind websocket.MessageType
	data []byte
}

// NewAgent prepares a radio. maxTX is the time-out timer.
func NewAgent(id *Identity, radioID string, port radio.Port, maxTX time.Duration, log *slog.Logger) (*Agent, error) {
	if maxTX <= 0 {
		return nil, errors.New("the transmit time-out must be more than zero")
	}
	enc, err := opus.NewEncoder(opus.WithBitrate(voiceBitrate), opus.WithApplication(opus.ApplicationVoIP))
	if err != nil {
		return nil, err
	}
	a := &Agent{
		id: id, radioID: radioID, port: port, caps: port.Capabilities(), log: log, enc: enc, deviceOK: true,
		keyer:   newKeyer(port, maxTX, log),
		out:     make(chan outMessage, 64),
		encoded: make([]byte, 1500),
		state:   link.RadioState{ID: radioID, Level: silence, Peak: silence},
	}
	a.looped.Store(time.Now().UnixNano())
	a.keyer.onTimeout = func(spurt uint64) { a.send(link.FromNode{Timeout: spurt}) }
	return a, nil
}

// Run keeps the radio connected until ctx ends. It always releases PTT before
// it returns.
func (a *Agent) Run(ctx context.Context) error {
	client, err := a.id.client()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	radioDone := make(chan struct{})
	go func() {
		defer close(radioDone)
		a.radioLoop(ctx)
	}()
	defer func() { <-radioDone }()
	defer a.keyer.drop()
	stayConnected(ctx, a.log, func() error {
		defer a.keyer.drop()
		return a.connect(ctx, client)
	})
	return nil
}

// client returns an HTTP client that is signed in as this node.
func (id *Identity) client() (*http.Client, error) {
	tlsConf, err := id.tlsConfig()
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: tlsConf}}, nil
}

// stayConnected calls connect again and again until ctx ends.
func stayConnected(ctx context.Context, log *slog.Logger, connect func() error) {
	backoff := time.Second
	for {
		started := time.Now()
		err := connect()
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			backoff = time.Second
		}
		// A random part keeps many nodes from reconnecting at the same moment.
		wait := backoff/2 + rand.N(backoff) //nolint:gosec // not a secret
		log.Warn("not connected to the control node", "error", err, "retryIn", wait.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

// dial connects to the control node.
func (id *Identity) dial(ctx context.Context, client *http.Client, path string) (*websocket.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(ctx, "wss://"+id.Address+path, &websocket.DialOptions{HTTPClient: client})
	if res != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil && res != nil {
		switch res.StatusCode {
		case http.StatusForbidden:
			return nil, errors.New("the control node does not accept this node; it may have been replaced")
		case http.StatusNotFound:
			return nil, errors.New("the control node is too old for this node; update the control node first")
		}
	}
	return conn, err
}

func (a *Agent) connect(ctx context.Context, client *http.Client) error {
	conn, err := a.id.dial(ctx, client, link.NodePath+"?"+link.RadioParam+"="+url.QueryEscape(a.radioID))
	if err != nil {
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxMessage)

	for len(a.out) > 0 {
		<-a.out // left over from the previous connection
	}
	a.send(link.FromNode{Hello: &link.Hello{Version: version.Version, Capabilities: a.caps, MaxTX: int(a.keyer.maxTX / time.Second)}})
	a.log.Info("connected to the control node", "address", a.id.Address)

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() { cancel(a.write(ctx, conn)) }()
	err = a.read(ctx, conn)
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return err
}

func (a *Agent) write(ctx context.Context, conn *websocket.Conn) error {
	ticker := time.NewTicker(link.BeatInterval)
	defer ticker.Stop()
	write := func(m outMessage) error {
		wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		defer cancel()
		return conn.Write(wctx, m.kind, m.data)
	}
	for {
		var m outMessage
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m = <-a.out:
		case <-ticker.C:
			m = encode(link.FromNode{Tick: a.keyer.nextTick()})
		}
		if err := write(m); err != nil {
			return err
		}
	}
}

func (a *Agent) read(ctx context.Context, conn *websocket.Conn) error {
	var (
		dec      opus.Decoder
		decSpurt uint64
		pcm      = make([]int16, maxPacketSamples)
	)
	for {
		rctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		kind, b, err := conn.Read(rctx)
		cancel()
		if err != nil {
			return err
		}
		if kind == websocket.MessageBinary {
			spurt, packet, err := link.DecodeAudio(b)
			if err != nil || spurt == 0 || spurt != a.keyer.current() {
				continue
			}
			if spurt != decSpurt {
				if dec, err = opus.NewDecoderWithOutput(radio.SampleRate, 1); err != nil {
					return err
				}
				decSpurt = spurt
			}
			n, err := dec.DecodeToInt16(packet, pcm)
			if err != nil {
				a.log.Debug("dropped a damaged audio packet", "error", err)
				continue
			}
			for i := 0; i+radio.FrameSamples <= n; i += radio.FrameSamples {
				_ = a.port.Transmit(radio.Frame(pcm[i : i+radio.FrameSamples])) // a lost card is reported as an event
			}
			continue
		}
		var m link.ToNode
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("unreadable message from the control node: %w", err)
		}
		switch {
		case m.Beat != nil:
			a.keyer.beat(*m.Beat)
		case m.SetChannel != 0:
			if a.keyer.current() != 0 {
				a.log.Warn("ignored a channel change while transmitting")
			} else if err := a.port.SetChannel(m.SetChannel); err != nil {
				a.log.Warn("could not change channel", "error", err)
			}
		}
	}
}

// radioLoop follows the radio, whether or not a control node is connected.
func (a *Agent) radioLoop(ctx context.Context) {
	check := time.NewTicker(radio.FrameDuration)
	defer check.Stop()
	full := time.NewTicker(time.Second)
	defer full.Stop()
	var last link.Status
	report := func(always bool) {
		ptt := a.port.PTT()
		if last.Transmitting && !ptt {
			a.releasedAt = time.Now()
		}
		a.receiving = a.squelch && (a.caps.FullDuplex || !ptt && time.Since(a.releasedAt) > afterTX)
		s := link.Status{
			Receiving: a.receiving, Transmitting: ptt,
			DeviceOK: a.deviceOK, Channel: a.port.Channel(),
		}
		if s.Transmitting != last.Transmitting {
			a.note("transmitting", ptt)
		}
		if s.Receiving != last.Receiving {
			a.note(fmt.Sprintf("receiving, sound at %.0f dB, peak %.0f dB", a.meter.level, a.meter.peak), a.receiving)
		}
		if always || s != last {
			last = s
			a.send(link.FromNode{Status: &s})
			a.publish(s)
		}
	}
	for {
		a.looped.Store(time.Now().UnixNano())
		select {
		case <-ctx.Done():
			return
		case e := <-a.port.Events():
			switch e.Kind {
			case radio.EventCOS:
				a.squelch = e.On
			case radio.EventDevice:
				a.deviceOK = e.On
				a.log.Info("radio interface card", "available", e.On)
				a.note("card available", e.On)
			case radio.EventCTCSS:
			}
			report(false)
		case f := <-a.port.Receive():
			a.keyer.frame()
			if a.meter.add(&f) {
				a.publish(last)
			}
			if a.receiving {
				a.sendAudio(&f)
			}
		case <-check.C:
			a.keyer.check()
			report(false)
		case <-full.C:
			report(true)
		}
	}
}

// publish makes the radio's state readable for State.
func (a *Agent) publish(s link.Status) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state.DeviceOK, a.state.Squelch, a.state.Transmitting = s.DeviceOK, a.squelch, s.Transmitting
	a.state.Level, a.state.Peak = a.meter.level, a.meter.peak
}

// State returns the radio's latest readings. It never waits for the card.
func (a *Agent) State() link.RadioState {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.state
	if a.stuck() {
		s.DeviceOK, s.Problem = false, "the card does not answer"
	}
	return s
}

func (a *Agent) stuck() bool {
	return time.Since(time.Unix(0, a.looped.Load())) > stuckAfter
}

// stuckOnAir reports a radio that may be transmitting while its card blocks the
// program. Only stopping the whole program can then release PTT.
func (a *Agent) stuckOnAir() bool { return a.keyer.onAir.Load() && a.stuck() }

// note remembers what happened, for a report.
func (a *Agent) note(what string, on bool) {
	word := "stop"
	if on {
		word = "start"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.notes = append(a.notes, fmt.Sprintf("%s %s: %s", time.Now().UTC().Format("15:04:05.000"), word, what))
	if len(a.notes) > keepNotes {
		a.notes = a.notes[len(a.notes)-keepNotes:]
	}
}

// silence is the level shown for no sound at all.
const silence = -96

// meter measures the received sound over 200 ms at a time.
type meter struct {
	sum         float64
	max         float64
	frames      int
	level, peak float64
}

// add reports whether there is a new reading.
func (m *meter) add(f *radio.Frame) bool {
	for _, v := range f {
		x := float64(v) / 32768
		m.sum += x * x
		m.max = max(m.max, math.Abs(x))
	}
	if m.frames++; m.frames < 10 {
		return false
	}
	db := func(x float64) float64 { return max(silence, math.Round(200*math.Log10(x))/10) }
	m.level, m.peak = db(math.Sqrt(m.sum/float64(m.frames*radio.FrameSamples))), db(m.max)
	m.sum, m.max, m.frames = 0, 0, 0
	return true
}

func (a *Agent) sendAudio(f *radio.Frame) {
	var pcm [radio.FrameSamples]float32
	for i, v := range f {
		pcm[i] = float32(v) / 32768
	}
	n, err := a.enc.EncodeFloat32(pcm[:], a.encoded)
	if err != nil {
		a.log.Error("could not encode audio", "error", err)
		return
	}
	a.queue(outMessage{websocket.MessageBinary, link.EncodeAudio(0, a.encoded[:n])})
}

func encode(m link.FromNode) outMessage {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err) // these messages always marshal
	}
	return outMessage{websocket.MessageText, b}
}

func (a *Agent) send(m link.FromNode) { a.queue(encode(m)) }

// queue drops messages while the link is stuck. Status is repeated every
// second, so nothing stays wrong for long.
func (a *Agent) queue(m outMessage) {
	select {
	case a.out <- m:
	default:
	}
}
