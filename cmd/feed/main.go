// SPDX-License-Identifier: Apache-2.0

// Command feed keeps the latest Instagram posts of the business account in
// memory and serves them, with their pictures, to the API of the site. It is
// the only part that calls Meta. The access token comes from OpenBao and is
// never served. The posts listener is internal to the cluster; /healthz,
// /readyz and /metrics are on a second, administrative listener.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/feed"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/feedconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/httpserver"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
)

// Set by the build through -ldflags -X.
var (
	version  = "dev"
	revision = "unknown"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Printf("feed %s (%s)\n", version, revision)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := healthcheck(os.Getenv("ADMIN_ADDR")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// healthcheck asks the admin listener of this process whether it lives. The image has no
// shell and no curl, so the container health check calls this subcommand.
func healthcheck(adminAddr string) error {
	if adminAddr == "" {
		adminAddr = feedconfig.DefaultAdminListenAddr
	}
	_, port, err := net.SplitHostPort(adminAddr)
	if err != nil {
		return fmt.Errorf("healthcheck: ADMIN_ADDR is not an address: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort("127.0.0.1", port)+"/healthz", nil) //nolint:gosec // loopback address, only the port comes from the environment
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // loopback address, only the port comes from the environment
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: status %d", resp.StatusCode)
	}
	return nil
}

func run() error {
	cfg, err := feedconfig.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	app := feed.New(cfg, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app.Start(ctx)
	logger.InfoContext(ctx, "feed starting", "version", version, "revision", revision)

	return httpserver.Run(ctx, logger, app.Health().Drain,
		httpserver.Listener{Name: "feed", Addr: cfg.ListenAddr, Handler: app.Handler()},
		httpserver.Listener{Name: "admin", Addr: cfg.AdminListenAddr, Handler: app.AdminHandler()},
	)
}
