// SPDX-License-Identifier: Apache-2.0

package httpserver_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/httpserver"
)

func TestMiddlewareChain(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	var gotRoute string
	var gotStatus int
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := httpserver.Chain(mux, httpserver.RequestID(),
		httpserver.AccessLog(logger, func(route string, status int, _ time.Duration) { gotRoute, gotStatus = route, status }),
		httpserver.Recover(logger))

	tests := []struct {
		name, path, route string
		status            int
	}{
		{"matched route", "/things/42", "GET /things/{id}", http.StatusOK},
		{"panic", "/boom", "GET /boom", http.StatusInternalServerError},
		{"unmatched", "/nope", "unmatched", http.StatusNotFound},
	}
	for _, tc := range tests {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
		req.Header.Set("User-Agent", "secret-agent")
		req.Header.Set("Referer", "https://example.test/")
		h.ServeHTTP(rec, req)
		if rec.Code != tc.status || gotRoute != tc.route || gotStatus != tc.status {
			t.Errorf("%s: code %d route %q status %d", tc.name, rec.Code, gotRoute, gotStatus)
		}
		if rec.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s: no X-Request-ID", tc.name)
		}
	}
	for _, banned := range []string{"secret-agent", "example.test"} {
		if strings.Contains(logs.String(), banned) {
			t.Errorf("log holds %q", banned)
		}
	}
	if !strings.Contains(logs.String(), `"client_ip":"192.0.2.1"`) {
		t.Errorf("log lacks the client address: %s", logs.String())
	}
}

func TestRunDrainsAndStops(t *testing.T) {
	t.Parallel()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	ctx, cancel := context.WithCancel(t.Context())
	drained := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- httpserver.Run(ctx, slog.New(slog.DiscardHandler), func() { close(drained) },
			httpserver.Listener{Name: "main", Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr, nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server never answered: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
	select {
	case <-drained:
	default:
		t.Error("drain was not called")
	}
}
