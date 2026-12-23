// SPDX-License-Identifier: Apache-2.0

package problem_test

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
)

func TestWriteSendsProblemJSONWithoutTheCause(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	problem.Write(rec, &problem.Error{Code: "boom", Status: http.StatusTeapot, Title: "Boom", Err: errors.New("internal detail")})
	if rec.Code != http.StatusTeapot || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("code %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["code"] != "boom" || got["title"] != "Boom" || got["status"] != float64(http.StatusTeapot) {
		t.Errorf("body = %v", got)
	}
	if strings.Contains(rec.Body.String(), "internal detail") {
		t.Errorf("the cause leaked: %s", rec.Body.String())
	}
}

func TestNotFoundHandler(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	problem.NotFoundHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("code = %d", rec.Code)
	}
}

func TestConstructorsAndOptionalParts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        *problem.Error
		status     int
		code       string
		retryAfter string
		fields     map[string]string
	}{
		{"forbidden", problem.Forbidden("cross_origin", "no"), http.StatusForbidden, "cross_origin", "", nil},
		{"too many requests rounds up", problem.TooManyRequests(1500 * time.Millisecond), http.StatusTooManyRequests, "rate_limited", "2", nil},
		{"unavailable without wait", problem.Unavailable("not_configured", ""), http.StatusServiceUnavailable, "not_configured", "", nil},
		{"unavailable with wait", func() *problem.Error {
			e := problem.Unavailable("mail_limit", "")
			e.RetryAfter = time.Minute
			return e
		}(), http.StatusServiceUnavailable, "mail_limit", "60", nil},
		{"invalid with fields", problem.Invalid("invalid_fields", map[string]string{"name": "required"}), http.StatusBadRequest, "invalid_fields", "", map[string]string{"name": "required"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			problem.Write(rec, tt.err)
			if rec.Code != tt.status || rec.Header().Get("Retry-After") != tt.retryAfter {
				t.Fatalf("status %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
			}
			var got struct {
				Code   string            `json:"code"`
				Fields map[string]string `json:"fields"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Code != tt.code || !maps.Equal(got.Fields, tt.fields) {
				t.Errorf("body = %s", rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("headers = %v", rec.Header())
			}
		})
	}
}
