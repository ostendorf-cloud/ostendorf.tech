// SPDX-License-Identifier: Apache-2.0

// Package httpserver holds the middleware and the listener loop every server of this
// repository shares.
package httpserver

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
)

// Middleware wraps a handler.
type Middleware func(http.Handler) http.Handler

// Chain applies the middleware so that the first one is the outermost.
func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

// RequestID gives every request an ID, puts it in the context and in the header X-Request-ID.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := newID()
			w.Header().Set("X-Request-ID", id)
			next.ServeHTTP(w, r.WithContext(logging.WithRequestID(r.Context(), id)))
		})
	}
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Recover turns a panic of a handler into a 500 and a log line.
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() { //nolint:contextcheck // the request context is read from r above; recover has none to pass
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler { //nolint:errorlint // the sentinel is compared by identity, as net/http does
						panic(v)
					}
					logger.ErrorContext(r.Context(), "handler panicked", "request_id", logging.RequestID(r.Context()), "panic", v, "stack", string(debug.Stack()))
					problem.Write(w, &problem.Error{Code: "internal", Status: http.StatusInternalServerError, Title: "Internal error"})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(p)
	s.bytes += int64(n)
	return n, err
}

// Unwrap lets http.ResponseController reach the real writer.
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Observer is told about every finished request. The route is the pattern of the mux, never
// the path, so its values are bounded.
type Observer func(route string, status int, duration time.Duration)

// AccessLog logs one line per request with method, route, status, bytes, duration and the
// client address, and no user agent or referrer. It calls observe, when set, after the line.
func AccessLog(logger *slog.Logger, observe Observer) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			if sw.status == 0 {
				sw.status = http.StatusOK
			}
			route := r.Pattern
			if route == "" {
				route = "unmatched"
			}
			d := time.Since(start)
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			logger.InfoContext(r.Context(), "request",
				"request_id", logging.RequestID(r.Context()),
				"method", r.Method, "route", route, "status", sw.status,
				"bytes", sw.bytes, "duration_ms", d.Milliseconds(), "client_ip", host)
			if observe != nil {
				observe(route, sw.status, d)
			}
		})
	}
}
