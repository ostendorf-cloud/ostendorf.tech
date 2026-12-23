// SPDX-License-Identifier: Apache-2.0

package health_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/health"
)

func get(t *testing.T, r *health.Registry, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	r.Handle(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}

func TestReadyz(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		check health.Check
		drain bool
		want  int
	}{
		{"no checks", nil, false, http.StatusOK},
		{"passing", func(context.Context) error { return nil }, false, http.StatusOK},
		{"failing", func(context.Context) error { return errors.New("down") }, false, http.StatusServiceUnavailable},
		{"slow", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, false, http.StatusServiceUnavailable},
		{"draining", func(context.Context) error { return nil }, true, http.StatusServiceUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := health.New(nil)
			if tc.check != nil {
				r.Add("x", 20*time.Millisecond, tc.check)
			}
			if tc.drain {
				r.Drain()
			}
			if got := get(t, r, "/readyz").Code; got != tc.want {
				t.Errorf("/readyz = %d, want %d", got, tc.want)
			}
			if got := get(t, r, "/healthz").Code; got != http.StatusOK {
				t.Errorf("/healthz = %d, want 200", got)
			}
		})
	}
}
