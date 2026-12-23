// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/feedconfig"
)

// newConfiguredApp builds the App the way main does, from a loaded
// configuration. feed.New performs no IO, so no socket opens.
func newConfiguredApp(t *testing.T) *App {
	t.Helper()
	values := map[string]string{
		"OPENBAO_ADDR":     "https://openbao.example.test",
		"OPENBAO_ROLE":     "feed",
		"OPENBAO_JWT_FILE": "/var/run/secrets/kubernetes.io/serviceaccount/token",
	}
	cfg, err := feedconfig.Load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("feedconfig.Load() error = %v", err)
	}
	return New(cfg, discardLogger())
}

func serve(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, path, nil))
	return rec
}

func TestApp_AdminHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"liveness", http.MethodGet, "/healthz", http.StatusOK},
		// No sync cycle has run, so the app is not ready yet.
		{"readiness before the first sync", http.MethodGet, "/readyz", http.StatusServiceUnavailable},
		{"metrics", http.MethodGet, "/metrics", http.StatusOK},
		{"posts are not served", http.MethodGet, "/api/v1/posts", http.StatusNotFound},
		{"images are not served", http.MethodGet, "/api/v1/posts/1/image", http.StatusNotFound},
		{"metrics refuse a post", http.MethodPost, "/metrics", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := newConfiguredApp(t)
			if got := serve(t, a.AdminHandler(), tt.method, tt.path).Code; got != tt.wantStatus {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, got, tt.wantStatus)
			}
		})
	}
}

func TestApp_Handler_KeepsProbesAndHidesMetrics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"liveness", "/healthz", http.StatusOK},
		{"readiness before the first sync", "/readyz", http.StatusServiceUnavailable},
		{"metrics stay on the admin listener", "/metrics", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := newConfiguredApp(t)
			if got := serve(t, a.Handler(), http.MethodGet, tt.path).Code; got != tt.wantStatus {
				t.Errorf("GET %s = %d, want %d", tt.path, got, tt.wantStatus)
			}
		})
	}
}
