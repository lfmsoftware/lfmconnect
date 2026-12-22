// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Package node is the radio node: it connects one radio to a control node.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/pion/opus"

	"github.com/khuopio/lfmconnect/internal/link"
	"github.com/khuopio/lfmconnect/internal/radio"
	"github.com/khuopio/lfmconnect/internal/version"
)

const (
	voiceBitrate = 32000
	maxBackoff   = 15 * time.Second
	// maxPacketSamples is the longest Opus packet, 120 ms.
	maxPacketSamples = radio.FrameSamples * 6
)

// Agent runs one radio.
type Agent struct {
	id    *Identity
	port  radio.Port
	keyer *keyer
	log   *slog.Logger
	enc   *opus.Encoder
	// updates is nil on nodes that do not update themselves.
	updates *Updater

	// out holds messages for the current connection.
	out chan outMessage

	// These belong to the radio loop.
	receiving bool
	busy      atomic.Bool // also read by the updater
	deviceOK  bool
	encoded   []byte
}

type outMessage struct {
	kind websocket.MessageType
	data []byte
}

// NewAgent prepares a radio node. maxTX is the time-out timer.
func NewAgent(id *Identity, port radio.Port, maxTX time.Duration, log *slog.Logger) (*Agent, error) {
	if maxTX <= 0 {
		return nil, errors.New("the transmit time-out must be more than zero")
	}
	enc, err := opus.NewEncoder(opus.WithBitrate(voiceBitrate), opus.WithApplication(opus.ApplicationVoIP))
	if err != nil {
		return nil, err
	}
	a := &Agent{
		id: id, port: port, log: log, enc: enc, deviceOK: true,
		keyer:   newKeyer(port, maxTX, log),
		out:     make(chan outMessage, 64),
		encoded: make([]byte, 1500),
	}
	a.keyer.onTimeout = func(spurt uint64) { a.send(link.FromNode{Timeout: spurt}) }
	return a, nil
}

// UpdateFrom lets the node update itself. Call it before Run.
func (a *Agent) UpdateFrom(platform, inbox, stateFile string) {
	a.updates = &Updater{
		Platform: platform, Inbox: inbox, StateFile: stateFile, Log: a.log,
		Busy:   a.busy.Load,
		Report: func(s link.UpdateStatus) { a.send(link.FromNode{Update: &s}) },
	}
}

// Run keeps the radio connected until ctx ends. It always releases PTT before
// it returns.
func (a *Agent) Run(ctx context.Context) error {
	tlsConf, err := a.id.tlsConfig()
	if err != nil {
		return err
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: tlsConf}}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if u := a.updates; u != nil {
		u.Address, u.Client = a.id.Address, client
		u.Linked(false)
		go u.Run(ctx)
	}
	radioDone := make(chan struct{})
	go func() {
		defer close(radioDone)
		a.radioLoop(ctx)
	}()
	defer func() { <-radioDone }()
	defer a.keyer.drop()

	backoff := time.Second
	for {
		started := time.Now()
		err := a.connect(ctx, client)
		a.keyer.drop()
		if ctx.Err() != nil {
			return nil //nolint:nilerr // stopping on request is not a failure
		}
		if time.Since(started) > time.Minute {
			backoff = time.Second
		}
		// A random part keeps many nodes from reconnecting at the same moment.
		wait := backoff/2 + rand.N(backoff) //nolint:gosec // not a secret
		a.log.Warn("not connected to the control node", "error", err, "retryIn", wait.Round(time.Millisecond))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (a *Agent) connect(ctx context.Context, client *http.Client) error {
	dialCtx, cancelDial := context.WithTimeout(ctx, 10*time.Second)
	defer cancelDial()
	conn, res, err := websocket.Dial(dialCtx, "wss://"+a.id.Address+link.NodePath, &websocket.DialOptions{HTTPClient: client})
	if res != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		if res != nil && res.StatusCode == http.StatusForbidden {
			return errors.New("the control node does not accept this node; it may have been replaced")
		}
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxMessage)

	for len(a.out) > 0 {
		<-a.out // left over from the previous connection
	}
	hello := link.Hello{Version: version.Version, Capabilities: a.port.Capabilities()}
	if a.updates != nil {
		hello.Platform = a.updates.Platform
	}
	a.send(link.FromNode{Hello: &hello})
	a.log.Info("connected to the control node", "address", a.id.Address)
	if a.updates != nil {
		status := a.updates.Status()
		a.send(link.FromNode{Update: &status})
		a.updates.Linked(true)
		defer a.updates.Linked(false)
	}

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
		case m.Update != nil && a.updates != nil:
			a.updates.Offer(ctx, *m.Update)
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
		s := link.Status{
			Receiving: a.receiving, Transmitting: a.port.PTT(),
			DeviceOK: a.deviceOK, Channel: a.port.Channel(),
		}
		if always || s != last {
			last = s
			a.send(link.FromNode{Status: &s})
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-a.port.Events():
			switch e.Kind {
			case radio.EventCOS:
				a.receiving = e.On
			case radio.EventDevice:
				a.deviceOK = e.On
				a.log.Warn("radio interface card", "available", e.On)
			case radio.EventCTCSS:
			}
			report(false)
		case f := <-a.port.Receive():
			if a.receiving {
				a.sendAudio(&f)
			}
		case <-check.C:
			a.keyer.check()
			a.busy.Store(a.receiving || a.port.PTT())
			report(false)
		case <-full.C:
			report(true)
		}
	}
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
