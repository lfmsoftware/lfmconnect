// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/lfmsoftware/lfmconnect/internal/link"
	"github.com/lfmsoftware/lfmconnect/internal/radio"
	"github.com/lfmsoftware/lfmconnect/internal/radio/cmedia"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

// Hardware finds and opens interface cards.
type Hardware interface {
	Cards() []radio.Card
	// Open is called with valid settings. A missing card is not an error: the
	// port reports it and waits for the card.
	Open(radio.Profile, radio.Settings, *slog.Logger) (radio.Port, error)
	// Release releases PTT on a card that a stopped program may have left keyed.
	Release(profile radio.Profile, card string) error
}

// RealHardware is the cards in this computer.
type RealHardware struct{}

const (
	sysDir = "/sys"
	devDir = "/dev"
)

// Cards implements Hardware.
func (RealHardware) Cards() []radio.Card {
	cards := []radio.Card{}
	for _, f := range cmedia.Scan(sysDir) {
		cards = append(cards, f.Card)
	}
	return cards
}

// Open implements Hardware.
func (RealHardware) Open(p radio.Profile, s radio.Settings, log *slog.Logger) (radio.Port, error) {
	if p.Driver != radio.DriverCMedia {
		return nil, errors.New("this node has real radio interfaces only")
	}
	return cmedia.New(sysDir, devDir, p, s, log), nil
}

// Release implements Hardware.
func (RealHardware) Release(p radio.Profile, card string) error {
	if p.Driver != radio.DriverCMedia {
		return nil
	}
	return cmedia.Release(sysDir, devDir, card, p)
}

// SimHardware is one simulated card. It is used instead of the real ones, never
// beside them, so that a test setting cannot key a real radio.
type SimHardware radio.SimOptions

// Cards implements Hardware.
func (SimHardware) Cards() []radio.Card {
	return []radio.Card{{ID: radio.CardSimulated, Name: "Simulated radio"}}
}

// Open implements Hardware.
func (h SimHardware) Open(p radio.Profile, _ radio.Settings, _ *slog.Logger) (radio.Port, error) {
	if p.Driver != radio.ProfileSimulated {
		return nil, errors.New("this node runs in simulation and does not use real radio interfaces")
	}
	return radio.NewSim(radio.SimOptions(h)), nil
}

// Release implements Hardware.
func (SimHardware) Release(radio.Profile, string) error { return nil }

// usedFile lists the cards in use, so that PTT can be released after a crash.
const usedFile = "cards-in-use.json"

type usedCard struct {
	Card    string `json:"card"`
	Profile string `json:"profile"`
}

// channelsFile keeps the channel of each radio over a restart.
const channelsFile = "channels.json"

func loadChannels(dir string, log *slog.Logger) map[string]int {
	channels := map[string]int{}
	b, err := os.ReadFile(filepath.Join(dir, channelsFile)) //nolint:gosec // the administrator chooses dir
	if err == nil {
		err = json.Unmarshal(b, &channels)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Warn("could not read the radios' channels, so they start on channel 1", "error", err)
	}
	if channels == nil {
		channels = map[string]int{}
	}
	return channels
}

// keepChannel remembers a radio's channel.
func (m *Manager) keepChannel(id string, channel int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.channels[id] = channel
	maps.DeleteFunc(m.channels, func(id string, _ int) bool { return m.radios[id] == nil })
	b, err := json.Marshal(m.channels)
	if err == nil {
		err = writeFile(filepath.Join(m.dir, channelsFile), b)
	}
	if err != nil {
		m.log.Warn("could not save the radio's channel for the next start", "error", err)
	}
}

// ReleaseAll releases PTT on every card that the node in dir was using.
func ReleaseAll(dir string, hw Hardware) error {
	b, err := os.ReadFile(filepath.Join(dir, usedFile)) //nolint:gosec // the administrator chooses dir
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var used []usedCard
	if err := json.Unmarshal(b, &used); err != nil {
		return err
	}
	var errs []error
	for _, u := range used {
		if p, ok := radio.FindProfile(u.Profile); ok {
			if err := hw.Release(p, u.Card); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", u.Card, err))
			}
		}
	}
	return errors.Join(errs...)
}

// Manager runs the radios that the control node has set up on this node.
type Manager struct {
	up    *uplink
	dir   string
	hw    Hardware
	maxTX time.Duration
	log   *slog.Logger

	mu sync.Mutex
	// updates is nil on nodes that do not update themselves.
	updates *Updater

	radios map[string]*runner
	order  []string
	// stopping holds radios that have been told to stop but may still use
	// their card.
	stopping []*runner
	// air belongs to the transmitter behind each card, and outlives its settings.
	air map[string]*airtime
	// channels is the channel last chosen for each radio, by its ID. A radio
	// returns to it when the node or its settings start it again.
	channels map[string]int
}

// runner is one radio with its card.
type runner struct {
	setup  link.RadioSetup
	cancel context.CancelFunc
	done   chan struct{}

	mu      sync.Mutex
	agent   *Agent
	port    radio.Port
	problem string
}

// NewManager prepares a node. maxTX is the time-out timer of every radio.
// Nothing sent by the control node can make it longer.
func NewManager(id *Identity, dir string, hw Hardware, maxTX time.Duration, log *slog.Logger) (*Manager, error) {
	if maxTX <= 0 {
		return nil, errors.New("the transmit time-out must be more than zero")
	}
	if err := ReleaseAll(dir, hw); err != nil {
		log.Warn("could not check that PTT is released; a missing card is the usual reason", "error", err)
	}
	up, err := newUplink(id, dir, log)
	if err != nil {
		return nil, err
	}
	return &Manager{
		up: up, dir: dir, hw: hw, maxTX: maxTX, log: log,
		radios: map[string]*runner{}, air: map[string]*airtime{}, channels: loadChannels(dir, log),
	}, nil
}

// UpdateItself lets the node install new versions. platform names its image, and
// stateFile is where the system's installer reports. Call it before Run.
func (m *Manager) UpdateItself(platform, stateFile string) {
	m.updates = &Updater{
		Platform: platform, Inbox: filepath.Join(m.dir, "update"), StateFile: stateFile, Busy: m.Busy, Log: m.log,
	}
}

// Run keeps the node connected until ctx ends. It releases PTT on every radio
// before it returns.
func (m *Manager) Run(ctx context.Context) error {
	defer m.stopAll()
	if u := m.updates; u != nil {
		u.Source = func() (string, *http.Client) {
			t, _ := m.up.goal()
			return t.Address, t.client
		}
		u.Linked(false)
		go u.Run(ctx)
	}
	stayConnected(ctx, m.log, m.up.woken, func() error { return m.connect(ctx) })
	return nil
}

func (m *Manager) stopAll() {
	m.mu.Lock()
	all := slices.Clone(m.stopping)
	for _, r := range m.radios {
		r.cancel()
		all = append(all, r)
	}
	m.mu.Unlock()
	for _, r := range all {
		<-r.done
	}
}

func (m *Manager) connect(ctx context.Context) error {
	t, left := m.up.goal()
	conn, err := t.dial(ctx, link.SetupPath)
	if err != nil {
		if ctx.Err() == nil {
			m.up.failed()
		}
		return err
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(link.MaxSetup)
	m.log.Info("connected to the control node", "address", t.Address)
	if m.updates != nil {
		m.updates.Linked(true)
		defer m.updates.Linked(false)
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	setups := make(chan link.NodeSetup, 8)
	go func() {
		for {
			_, b, err := conn.Read(ctx)
			if err != nil {
				cancel(err)
				return
			}
			var s link.NodeSetup
			if err := json.Unmarshal(b, &s); err != nil {
				cancel(fmt.Errorf("unreadable message from the control node: %w", err))
				return
			}
			select {
			case setups <- s:
			case <-ctx.Done():
				return
			}
		}
	}()

	send := func(report bool) error {
		s := m.State()
		if report {
			s.Report = m.Report()
		}
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		wctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		defer cancel()
		return conn.Write(wctx, websocket.MessageText, b)
	}
	if err := send(false); err != nil {
		return err
	}
	m.up.connected()
	go func() { cancel(m.probe(ctx, conn)) }()
	tick := time.NewTicker(link.WatchInterval)
	defer tick.Stop()
	sent, watched := time.Now(), time.Time{}
	for {
		report := false
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-left:
			return errMoved
		case s := <-setups:
			if len(s.Controls) > 0 {
				m.up.update(s.Controls)
			}
			if s.Radios != nil {
				m.apply(s.Radios)
			}
			if s.Update != nil && m.updates != nil {
				m.updates.Offer(ctx, *s.Update)
			}
			if s.Watch {
				watched = time.Now()
			}
			report = s.Report
		case <-tick.C:
			if time.Since(watched) > link.WatchFor && time.Since(sent) < link.StateInterval {
				continue
			}
		}
		if err := send(report); err != nil {
			return err
		}
		sent = time.Now()
	}
}

// probe finds out soon when the control node has gone without closing the
// connection. That matters only if there is another one to go to.
func (m *Manager) probe(ctx context.Context, conn *websocket.Conn) error {
	tick := time.NewTicker(link.DeadAfter / 2)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
		if !m.up.several() {
			continue
		}
		pctx, cancel := context.WithTimeout(ctx, link.DeadAfter)
		err := conn.Ping(pctx)
		cancel()
		if err != nil {
			return errors.New("the control node does not answer")
		}
	}
}

// apply makes the running radios match the setup. It does not wait for a card.
func (m *Manager) apply(setups []link.RadioSetup) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopping = slices.DeleteFunc(m.stopping, func(r *runner) bool {
		select {
		case <-r.done:
			return true
		default:
			return false
		}
	})
	want := map[string]link.RadioSetup{}
	users := map[string]int{}
	m.order = nil
	for _, s := range setups {
		want[s.ID] = s
		users[s.Settings.Card]++
		m.order = append(m.order, s.ID)
	}
	for id, r := range m.radios {
		if want[id] != r.setup || users[r.setup.Settings.Card] > 1 {
			r.cancel()
			delete(m.radios, id)
			m.stopping = append(m.stopping, r)
		}
	}
	var fresh []*runner
	for id, s := range want {
		if m.radios[id] != nil {
			continue
		}
		r := &runner{setup: s, cancel: func() {}, done: make(chan struct{})}
		m.radios[id] = r
		if err := s.Settings.Validate(); err != nil {
			r.problem = err.Error()
		} else if users[s.Settings.Card] > 1 {
			r.problem = "two radios are set to use this card"
		}
		if r.problem != "" {
			m.log.Error("this radio cannot run", "radio", id, "error", r.problem)
			close(r.done)
			continue
		}
		fresh = append(fresh, r)
	}
	err := m.saveUsed()
	if err != nil {
		// Without the list, a crash could leave a radio transmitting.
		m.log.Error("could not save which cards are in use, so no new radio starts", "error", err)
	}
	for _, r := range fresh {
		if err != nil {
			r.problem = "the node cannot write to its disk"
			close(r.done)
			continue
		}
		ctx, cancel := context.WithCancel(context.Background()) //nolint:gosec // called when the radio is stopped
		r.cancel = cancel
		go m.runRadio(ctx, r, slices.Clone(m.stopping))
	}
}

// timer returns the time-out timer of a radio. The radio's talk time limit can
// make it shorter, never longer. The control node enforces the limit, so the
// timer runs a little longer and acts only if the control node fails.
func (m *Manager) timer(s link.RadioSetup) time.Duration {
	if s.TalkLimit <= 0 {
		return m.maxTX
	}
	return min(m.maxTX, time.Duration(s.TalkLimit)*time.Second+limitMargin)
}

const limitMargin = 2 * time.Second

// saveUsed writes down the cards that are or may still be in use.
func (m *Manager) saveUsed() error {
	used := []usedCard{}
	add := func(r *runner) {
		r.mu.Lock()
		defer r.mu.Unlock()
		u := usedCard{Card: r.setup.Settings.Card, Profile: r.setup.Settings.Profile}
		if r.problem == "" && !slices.Contains(used, u) {
			used = append(used, u)
		}
	}
	for _, r := range m.stopping {
		add(r)
	}
	for _, id := range m.order {
		add(m.radios[id])
	}
	b, err := json.Marshal(used)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.dir, 0o700); err != nil {
		return err
	}
	return writeFile(filepath.Join(m.dir, usedFile), b)
}

func (m *Manager) airOf(card string) *airtime {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.air[card] == nil {
		m.air[card] = &airtime{}
	}
	return m.air[card]
}

// runRadio runs one radio until ctx ends. A crash in here must not be caught:
// only the end of the whole program makes systemd release PTT.
func (m *Manager) runRadio(ctx context.Context, r *runner, before []*runner) {
	defer close(r.done)
	// The card may still be in use by the same radio with its old settings.
	for _, b := range before {
		if b.setup.Settings.Card != r.setup.Settings.Card {
			continue
		}
		select {
		case <-b.done:
		case <-ctx.Done():
			return
		}
	}
	log := m.log.With("radio", r.setup.ID)
	profile, _ := radio.FindProfile(r.setup.Settings.Profile) // Validate has checked it
	port, err := m.hw.Open(profile, r.setup.Settings, log)
	if err != nil {
		r.fail(log, err)
		return
	}
	defer func() { _ = port.Close() }()
	m.mu.Lock()
	channel := m.channels[r.setup.ID]
	m.mu.Unlock()
	if channel > 0 && channel <= port.Capabilities().Channels {
		if err := port.SetChannel(channel); err != nil {
			log.Warn("could not change channel", "error", err)
		}
	}
	agent, err := newAgent(m.up, r.setup.ID, port, m.timer(r.setup), log)
	if err != nil {
		r.fail(log, err)
		return
	}
	// Whatever used the card before has stopped, so nothing else uses this.
	agent.keyer.air = m.airOf(r.setup.Settings.Card)
	agent.onChannel = func(n int) { m.keepChannel(r.setup.ID, n) }
	r.mu.Lock()
	r.agent, r.port = agent, port
	r.mu.Unlock()
	log.Info("radio started", "card", r.setup.Settings.Card, "kind", profile.ID)
	if err := agent.Run(ctx); err != nil {
		r.fail(log, err)
	}
}

func (r *runner) fail(log *slog.Logger, err error) {
	log.Error("this radio cannot run", "error", err)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.problem = err.Error()
}

func (r *runner) state() link.RadioState {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := link.RadioState{ID: r.setup.ID, Level: silence, Peak: silence}
	if r.agent != nil {
		s = r.agent.State()
	}
	if r.problem != "" {
		s.DeviceOK, s.Problem = false, r.problem
	}
	return s
}

// each returns the radios in the order of the setup, then those stopping.
func (m *Manager) each(stopping bool) []*runner {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []*runner
	for _, id := range m.order {
		all = append(all, m.radios[id])
	}
	if stopping {
		all = append(all, m.stopping...)
	}
	return all
}

// State describes the node, its cards and its radios.
func (m *Manager) State() link.NodeState {
	s := link.NodeState{Version: version.Version, Roams: true, Computer: computer(), Cards: m.hw.Cards(), Radios: []link.RadioState{}}
	for _, r := range m.each(false) {
		s.Radios = append(s.Radios, r.state())
	}
	if m.updates != nil {
		u := m.updates.Status()
		s.Platform, s.Update = m.updates.Platform, &u
	}
	return s
}

// Healthy is false when a radio may be stuck on the air because its card blocks
// the program. The program must then be stopped from outside. Any other fault
// leaves the other radios running.
func (m *Manager) Healthy() bool {
	return !slices.ContainsFunc(m.each(true), func(r *runner) bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.agent != nil && r.agent.stuckOnAir()
	})
}

// Busy reports whether any radio is receiving or transmitting. It is a bad
// moment to restart.
func (m *Manager) Busy() bool {
	return slices.ContainsFunc(m.each(true), func(r *runner) bool {
		s := r.state()
		return s.Squelch || s.Transmitting
	})
}

// Report describes the node for finding faults. It holds no names, addresses,
// keys or serial numbers.
func (m *Manager) Report() string {
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	kernel, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	line("LFMconnect radio node report, %s", time.Now().UTC().Format(time.RFC3339))
	line("version %s, %s, kernel %s", version.Version, runtime.GOARCH, strings.TrimSpace(string(kernel)))
	line("computer: %s", computer())
	cards := m.hw.Cards()
	line("\n%d interface cards found", len(cards))
	for _, c := range cards {
		line("- %s, known by its %s", c.Name, map[bool]string{true: "USB port", false: "serial number"}[c.ByPort])
		if c.Problem != "" {
			line("  problem: %s", c.Problem)
		}
	}
	for i, r := range m.each(false) {
		s := r.state()
		set := r.setup.Settings
		line("\nradio %d", i+1)
		line("- kind %s, receive level %d, boost %v, transmit level %d, squelch high %v, duplex %v",
			set.Profile, set.RXLevel, set.RXBoost, set.TXLevel, set.SquelchHigh, set.Duplex)
		line("- now: card ok %v, squelch open %v, sound %.0f dB, peak %.0f dB, transmitting %v", s.DeviceOK, s.Squelch, s.Level, s.Peak, s.Transmitting)
		if s.Problem != "" {
			line("- problem: %s", s.Problem)
		}
		for _, l := range r.report() {
			line("- %s", l)
		}
	}
	return b.String()
}

// report does not wait long for a card that hangs.
func (r *runner) report() []string {
	r.mu.Lock()
	agent, port := r.agent, r.port
	r.mu.Unlock()
	if agent == nil {
		return nil
	}
	lines := []string{"the card does not answer"}
	if p, ok := port.(radio.Reporter); ok {
		got := make(chan []string, 1)
		go func() { got <- p.Report() }()
		select {
		case lines = <-got:
		case <-time.After(time.Second):
		}
	} else {
		lines = nil
	}
	agent.mu.Lock()
	defer agent.mu.Unlock()
	return append(slices.Clone(lines), agent.notes...)
}

// computer returns the model of this computer.
var computer = sync.OnceValue(func() string {
	for _, f := range []string{"/proc/device-tree/model", "/sys/class/dmi/id/product_name"} {
		if b, err := os.ReadFile(f); err == nil { //nolint:gosec // fixed names
			return strings.Trim(string(b), "\x00\n ")
		}
	}
	return "unknown"
})
