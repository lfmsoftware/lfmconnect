// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

// Command lfm-control runs an LFMconnect control node.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/lfmsoftware/lfmconnect/internal/control"
	"github.com/lfmsoftware/lfmconnect/internal/version"
)

// Every setting can be given as a flag or as an environment variable.
func setting(name, env, value, usage string) *string {
	if v, ok := os.LookupEnv(env); ok {
		value = v
	}
	return flag.String(name, value, usage+" ("+env+")")
}

func main() {
	if err := run(); err != nil {
		slog.Error("the control node stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	showVersion := flag.Bool("version", false, "print the version, copyright and licence, and exit")
	var (
		dir       = setting("data", "LFM_DATA", "data", "folder for the database and keys")
		name      = setting("name", "LFM_NAME", "", "this control node's name; it must never change")
		web       = setting("web", "LFM_WEB_ADDR", ":8443", "address for the web dispatcher")
		nodes     = setting("nodes", "LFM_NODE_ADDR", ":8444", "address for radio nodes")
		nodeHost  = setting("node-host", "LFM_NODE_HOST", "", "host and port that radio nodes connect to; the default is the first domain, or localhost")
		setup     = setting("setup", "LFM_SETUP_ADDR", "127.0.0.1:8445", "loopback address for the setup wizard")
		media     = setting("media-port", "LFM_MEDIA_PORT", "8443", "UDP port for the audio of browsers and radio nodes")
		publicIP  = setting("public-ip", "LFM_PUBLIC_IP", "", "public IP address, if this computer is behind address translation")
		domains   = setting("domains", "LFM_DOMAINS", "", "names of the web address, separated by commas; certificates come from Let's Encrypt, which needs port 443")
		tlsCert   = setting("tls-cert", "LFM_TLS_CERT", "", "certificate file for the web address, instead of Let's Encrypt")
		tlsKey    = setting("tls-key", "LFM_TLS_KEY", "", "key file for -tls-cert")
		proxies   = setting("trusted-proxies", "LFM_TRUSTED_PROXIES", "", "networks of reverse proxies in front of the web address, separated by commas")
		updates   = setting("node-updates", "LFM_NODE_UPDATES", "", "folder with updates for radio nodes; without it, they are not updated")
		reset     = flag.String("reset-passkeys", "", "remove all passkeys of the user with this cluster handle, and exit; only on the main control node, while it is stopped")
		showDebug = flag.Bool("debug", false, "log more")
	)
	flag.Parse()
	if *showVersion {
		fmt.Println("lfm-control", version.String())
		fmt.Println(version.Notice)
		return nil
	}
	level := slog.LevelInfo
	if *showDebug {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(log)

	cfg := control.Config{
		Dir: *dir, Name: *name, WebAddr: *web, NodeAddr: *nodes, NodeHost: *nodeHost, SetupAddr: *setup,
		PublicIP: *publicIP, Domains: list(*domains), TLSCert: *tlsCert, TLSKey: *tlsKey,
		NodeUpdates: *updates,
	}
	if cfg.Name == "" {
		return fmt.Errorf("give this control node a name with -name or LFM_NAME")
	}
	var err error
	if cfg.MediaPort, err = strconv.Atoi(*media); err != nil {
		return fmt.Errorf("media port: %w", err)
	}
	for _, p := range list(*proxies) {
		prefix, err := netip.ParsePrefix(p)
		if err != nil {
			return fmt.Errorf("trusted proxies: %w", err)
		}
		cfg.TrustedProxies = append(cfg.TrustedProxies, prefix)
	}
	if cfg.NodeHost == "" {
		_, port, err := net.SplitHostPort(cfg.NodeAddr)
		if err != nil {
			return fmt.Errorf("radio node address: %w", err)
		}
		host := "localhost"
		if len(cfg.Domains) > 0 {
			host = cfg.Domains[0]
		}
		cfg.NodeHost = net.JoinHostPort(host, port)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Info("starting", "version", version.String())
	srv, err := control.New(cfg, log)
	if err != nil {
		return err
	}
	if *reset != "" {
		n, err := srv.ResetPasskeys(*reset)
		if err != nil {
			return fmt.Errorf("removing passkeys: %w", err)
		}
		fmt.Printf("%d passkeys of %s removed\n", n, *reset)
		return nil
	}
	return srv.Run(ctx)
}

func list(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
}
