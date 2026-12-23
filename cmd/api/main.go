// SPDX-License-Identifier: Apache-2.0

// Command api is the HTTP API of ostendorf.tech. It serves the Instagram posts of the feed
// service, the contact form (a proof of work, then a mail over SMTP) and the facts of the
// operator. The public listener serves /v1/...; /healthz, /readyz and /metrics are on a second,
// administrative listener.
//
// It must run as one replica with the deployment strategy Recreate. The rate limits, the
// ceiling of mails per hour and the record of used proofs of work live in the memory of this
// process, so a second replica, or a rolling update that runs two at once, doubles every limit.
// The only secret is the SMTP password, from SMTP_PASSWORD or SMTP_PASSWORD_FILE.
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

	"github.com/ostendorf-cloud/ostendorf.tech/internal/api"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/apiconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/feedclient"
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
		fmt.Printf("api %s (%s)\n", version, revision)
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
		adminAddr = apiconfig.DefaultAdminListenAddr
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
	cfg, err := apiconfig.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	cache := &feedclient.Cache{}
	srv, err := api.New(cfg, api.Deps{Logger: logger, Cache: cache})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.FeedURL != "" {
		syncer := &feedclient.Syncer{Client: feedclient.New(cfg.FeedURL), Cache: cache, Logger: logger}
		go syncer.Run(ctx, cfg.FeedRefreshInterval)
	} else {
		logger.WarnContext(ctx, "FEED_URL is not set: the list of Instagram posts stays empty")
	}
	logger.InfoContext(ctx, "api starting", "version", version, "revision", revision, "contact_form", cfg.SMTP != nil)

	return httpserver.Run(ctx, logger, srv.Drain,
		httpserver.Listener{Name: "api", Addr: cfg.ListenAddr, Handler: srv.Handler()},
		httpserver.Listener{Name: "admin", Addr: cfg.AdminListenAddr, Handler: srv.AdminHandler()},
	)
}
