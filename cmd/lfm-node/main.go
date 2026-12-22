// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Command lfm-node runs an LFMconnect radio node.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/node"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

const (
	defaultMaxTX = 2 * time.Minute
	// updateState is written by deploy/node/image/files/common/usr/lib/lfmconnect/updater.
	updateState = "/run/lfmconnect/update"
)

func main() {
	if err := run(); err != nil {
		slog.Error("the radio node stopped", "error", err)
		os.Exit(1)
	}
}

func envOr(name, value string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return value
}

func run() error {
	var (
		showVersion = flag.Bool("version", false, "print the version, copyright and licence, and exit")
		dir         = flag.String("data", envOr("LFM_DATA", "data-node"), "folder for the node's identity (LFM_DATA)")
		enrolFile   = flag.String("enrol", envOr("LFM_ENROL_FILE", ""), "file with an enrolment code; it is used once and then deleted (LFM_ENROL_FILE)")
		platform    = flag.String("platform", envOr("LFM_PLATFORM", ""), "kind of image that this node runs from, \"pc\" or \"rpi\"; the node then updates itself (LFM_PLATFORM)")
		maxTX       = flag.Duration("max-tx", defaultMaxTX, "time-out timer: the longest single transmission of a radio")
		cards       = flag.Bool("cards", false, "list the radio interface cards in this computer and exit; this cannot transmit")
		release     = flag.Bool("release", false, "release PTT on the cards that were in use and exit; systemd does this after the program has stopped")
		sim         = flag.Bool("sim", false, "use one simulated radio interface instead of the real cards")
		simCalls    = flag.Duration("sim-calls", 0, "like -sim, and make a call this often")
		simParrot   = flag.Bool("sim-parrot", false, "like -sim, and play every transmission back")
	)
	flag.Parse()
	if *showVersion {
		fmt.Println("lfm-node", version.String())
		fmt.Println(version.Notice)
		return nil
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var hw node.Hardware = node.RealHardware{}
	if *sim || *simCalls > 0 || *simParrot {
		hw = node.SimHardware{CallEvery: *simCalls, Parrot: *simParrot}
	}
	switch {
	case *cards:
		listCards(hw)
		return nil
	case *release:
		return node.ReleaseAll(*dir, hw)
	}

	var manager atomic.Pointer[node.Manager]
	go keepAlive(ctx, func() bool { m := manager.Load(); return m == nil || m.Healthy() }, log)

	id, err := identity(ctx, log, *dir, *enrolFile)
	if err != nil {
		return err
	}
	log.Info("starting", "version", version.String(), "node", id.NodeID)
	m, err := node.NewManager(id, *dir, hw, *maxTX, log)
	if err != nil {
		return err
	}
	if *platform != "" {
		m.UpdateItself(*platform, updateState)
	}
	manager.Store(m)
	return m.Run(ctx)
}

func listCards(hw node.Hardware) {
	cards := hw.Cards()
	if len(cards) == 0 {
		fmt.Println("No radio interface cards found.")
	}
	for _, c := range cards {
		fmt.Printf("%s\n  known as: %s\n", c.Name, c.ID)
		if c.Problem != "" {
			fmt.Printf("  cannot be used: %s\n", c.Problem)
		}
	}
}

// keepAlive tells systemd that the program works. Without this, systemd kills
// the program and releases PTT, which is what a hanging card needs.
func keepAlive(ctx context.Context, healthy func() bool, log *slog.Logger) {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" || os.Getenv("WATCHDOG_USEC") == "" {
		return
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unixgram", socket)
	if err != nil {
		log.Error("cannot reach systemd's watchdog", "error", err)
		return
	}
	defer func() { _ = conn.Close() }()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		if healthy() {
			_, _ = conn.Write([]byte("WATCHDOG=1")) // a failure looks like a hang, as it should
		} else {
			log.Error("a radio may be stuck on the air; waiting to be stopped") //nolint:gosec // the loop must outlive ctx, see below
		}
		// Not ctx.Done: the watchdog also guards an orderly stop.
		<-t.C
	}
}

// identity enrols the node if there is an enrolment file, and otherwise loads
// the identity from an earlier enrolment. A code that doesn't work must not stop
// a node that is already enrolled.
func identity(ctx context.Context, log *slog.Logger, dir, enrolFile string) (*node.Identity, error) {
	if enrolFile != "" {
		code, err := os.ReadFile(enrolFile) //nolint:gosec // the administrator chooses the file
		switch {
		case err == nil:
			id, err := node.Enrol(ctx, dir, string(code))
			if err != nil {
				if old, oldErr := node.LoadIdentity(dir); oldErr == nil {
					log.Warn("the enrolment code does not work; staying enrolled as before", "error", err)
					return old, nil
				}
				return nil, fmt.Errorf("enrolling: %w", err)
			}
			if err := os.Remove(enrolFile); err != nil {
				log.Warn("could not delete the used enrolment file", "error", err)
			}
			log.Info("this radio node is now enrolled")
			return id, nil
		case !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
	}
	id, err := node.LoadIdentity(dir)
	if errors.Is(err, node.ErrNotEnrolled) {
		return nil, fmt.Errorf("%w; save the enrolment code in a file and give it with -enrol", err)
	}
	return id, err
}
