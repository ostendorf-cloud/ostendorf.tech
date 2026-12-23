// SPDX-License-Identifier: Apache-2.0

// Package health answers /healthz and /readyz from a registry of checks.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultTimeout bounds a check that names no timeout.
const DefaultTimeout = 2 * time.Second

// Check reports nil when the part it watches can serve.
type Check func(ctx context.Context) error

type namedCheck struct {
	name    string
	timeout time.Duration
	run     Check
}

// Registry holds the readiness checks and the draining flag.
type Registry struct {
	logger   *slog.Logger
	mu       sync.RWMutex
	checks   []namedCheck
	draining atomic.Bool
}

// New returns an empty registry. Failed checks are logged to logger.
func New(logger *slog.Logger) *Registry {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Registry{logger: logger}
}

// Add registers a check. A timeout of zero or less means DefaultTimeout.
func (r *Registry) Add(name string, timeout time.Duration, check Check) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checks = append(r.checks, namedCheck{name: name, timeout: timeout, run: check})
}

// Drain makes /readyz answer 503 from now on, so a load balancer stops sending requests.
func (r *Registry) Drain() { r.draining.Store(true) }

// Handle mounts GET /healthz and GET /readyz on mux.
func (r *Registry) Handle(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", r.live)
	mux.HandleFunc("GET /readyz", r.ready)
}

type body struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

func (r *Registry) live(w http.ResponseWriter, _ *http.Request) {
	write(w, http.StatusOK, body{Status: "ok"})
}

func (r *Registry) ready(w http.ResponseWriter, req *http.Request) {
	if r.draining.Load() {
		write(w, http.StatusServiceUnavailable, body{Status: "draining"})
		return
	}
	r.mu.RLock()
	checks := append([]namedCheck(nil), r.checks...)
	r.mu.RUnlock()

	failures := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, c := range checks {
		wg.Add(1)
		go func() { //nolint:contextcheck // runCheck gets the request context
			defer wg.Done()
			reason, err := runCheck(req.Context(), c)
			if reason == "" {
				return
			}
			r.logger.WarnContext(req.Context(), "readiness check did not pass", "check", c.name, "reason", reason, "error", err.Error())
			mu.Lock()
			failures[c.name] = reason
			mu.Unlock()
		}()
	}
	wg.Wait()
	if len(failures) > 0 {
		write(w, http.StatusServiceUnavailable, body{Status: "unavailable", Checks: failures})
		return
	}
	write(w, http.StatusOK, body{Status: "ready"})
}

func runCheck(ctx context.Context, c namedCheck) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- c.run(ctx) }()
	select {
	case err := <-result:
		if err == nil {
			return "", nil
		}
		return "failed", err
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "timeout", ctx.Err()
		}
		return "failed", ctx.Err()
	}
}

func write(w http.ResponseWriter, code int, b body) {
	payload, err := json.Marshal(b)
	if err != nil {
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = w.Write(payload)
}
