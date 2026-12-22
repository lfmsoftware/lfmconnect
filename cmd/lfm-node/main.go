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
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/khuopio/lfmconnect/internal/node"
	"github.com/khuopio/lfmconnect/internal/radio"
	"github.com/khuopio/lfmconnect/internal/version"
)

const defaultMaxTX = 2 * time.Minute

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
		driver      = flag.String("driver", envOr("LFM_DRIVER", "simulated"), "radio interface driver; only \"simulated\" exists so far (LFM_DRIVER)")
		platform    = flag.String("platform", envOr("LFM_PLATFORM", ""), "kind of image that this node runs from, \"pc\" or \"rpi\"; the node then updates itself (LFM_PLATFORM)")
		maxTX       = flag.Duration("max-tx", defaultMaxTX, "time-out timer: the longest single transmission")
		simCalls    = flag.Duration("sim-calls", 0, "simulated radio: make a call this often")
		simParrot   = flag.Bool("sim-parrot", false, "simulated radio: play every transmission back")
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

	id, err := identity(ctx, log, *dir, *enrolFile)
	if err != nil {
		return err
	}
	if *driver != "simulated" {
		return fmt.Errorf("unknown radio interface driver %q", *driver)
	}
	port := radio.NewSim(radio.SimOptions{CallEvery: *simCalls, Parrot: *simParrot})
	defer func() { _ = port.Close() }()

	log.Info("starting", "version", version.String(), "driver", *driver, "radio", id.RadioID)
	agent, err := node.NewAgent(id, port, *maxTX, log)
	if err != nil {
		return err
	}
	if *platform != "" {
		agent.UpdateFrom(*platform, filepath.Join(*dir, "update"), "/run/lfmconnect/update")
	}
	return agent.Run(ctx)
}

// identity enrols the node if there is an enrolment file, and otherwise loads
// the identity from an earlier enrolment.
func identity(ctx context.Context, log *slog.Logger, dir, enrolFile string) (*node.Identity, error) {
	if enrolFile != "" {
		code, err := os.ReadFile(enrolFile) //nolint:gosec // the administrator chooses the file
		switch {
		case err == nil:
			id, err := node.Enrol(ctx, dir, string(code))
			if err != nil {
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
