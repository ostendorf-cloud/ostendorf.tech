// SPDX-License-Identifier: Apache-2.0

package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/metrics"
)

func TestObserveAndHandler(t *testing.T) {
	t.Parallel()
	r := metrics.New()
	r.Observe("GET /x/{id}", http.StatusOK, 10*time.Millisecond)
	r.Observe("GET /x/{id}", http.StatusOK, 10*time.Millisecond)
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`ostendorf_tech_http_requests_total{route="GET /x/{id}",status="200"} 2`,
		`ostendorf_tech_http_request_duration_seconds_count{route="GET /x/{id}"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics lack %q", want)
		}
	}
}
