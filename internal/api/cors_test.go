// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apiconfig"
)

const siteOrigin = "http://localhost:3000"

func ownHost(c *apiconfig.Config) { c.APIURL = &url.URL{Scheme: "https", Host: "api.example.org"} }

func TestCORSAllowsOnlyTheSite(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, method, path, origin string
		status                     int
		allowed                    string
	}{
		{"read from the site", http.MethodGet, "/v1/operator", siteOrigin, 200, siteOrigin},
		{"an error stays readable", http.MethodGet, "/v1/nope", siteOrigin, 404, siteOrigin},
		{"a refused message stays readable", http.MethodPost, "/v1/contact", siteOrigin, 415, siteOrigin},
		{"another origin", http.MethodGet, "/v1/operator", "https://evil.example", 200, ""},
		{"another port", http.MethodGet, "/v1/operator", "http://localhost:3001", 200, ""},
		{"a longer host", http.MethodGet, "/v1/operator", siteOrigin + ".evil.example", 200, ""},
		{"null", http.MethodGet, "/v1/operator", "null", 200, ""},
		{"message from another origin", http.MethodPost, "/v1/contact", "https://evil.example", 403, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := newEnv(t, ownHost).do(t, tt.method, tt.path, "", map[string]string{"Origin": tt.origin})
			if rec.Code != tt.status {
				t.Errorf("status %d, want %d", rec.Code, tt.status)
			}
			h := rec.Header()
			if got := h.Get("Access-Control-Allow-Origin"); got != tt.allowed {
				t.Errorf("allowed origin %q, want %q", got, tt.allowed)
			}
			if h.Get("Vary") != "Origin" || h.Get("Access-Control-Allow-Credentials") != "" {
				t.Errorf("headers %v", h)
			}
		})
	}
}

func TestCORSPreflight(t *testing.T) {
	t.Parallel()
	preflight := func(origin string) map[string]string {
		return map[string]string{
			"Origin": origin, "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "content-type",
		}
	}
	e := newEnv(t, ownHost)
	rec := e.do(t, http.MethodOptions, "/v1/contact", "", preflight(siteOrigin))
	h := rec.Header()
	if rec.Code != http.StatusNoContent || h.Get("Access-Control-Allow-Origin") != siteOrigin ||
		h.Get("Access-Control-Allow-Methods") != "GET, POST" || h.Get("Access-Control-Allow-Headers") != "Content-Type" {
		t.Errorf("%d %v", rec.Code, h)
	}
	rec = e.do(t, http.MethodOptions, "/v1/contact", "", preflight("https://evil.example"))
	if rec.Code == http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" ||
		rec.Header().Get("Access-Control-Allow-Methods") != "" {
		t.Errorf("another origin: %d %v", rec.Code, rec.Header())
	}
}

func TestContactFromTheSiteOnAnotherHost(t *testing.T) {
	t.Parallel()
	e := newEnv(t, ownHost)
	rec := e.do(t, http.MethodPost, "/v1/contact", jsonOf(t, validBody(e.solvedPow(t))), map[string]string{
		"Content-Type": "application/json", "Origin": siteOrigin, "Sec-Fetch-Site": "same-site",
	})
	if rec.Code != http.StatusNoContent || e.sender.count() != 1 {
		t.Fatalf("%d %q, sent %d", rec.Code, rec.Body.String(), e.sender.count())
	}
}

func TestCORSComparesTheOriginAsABrowserWritesIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t, ownHost, func(c *apiconfig.Config) { c.SiteURL = &url.URL{Scheme: "https", Host: "Example.org:443"} })
	rec := e.do(t, http.MethodGet, "/v1/operator", "", map[string]string{"Origin": "https://example.org"})
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.org" {
		t.Errorf("allowed origin %q", got)
	}
}

func TestNoCORSOnTheHostOfTheSite(t *testing.T) {
	t.Parallel()
	rec := newEnv(t).do(t, http.MethodGet, "/v1/operator", "", map[string]string{"Origin": siteOrigin})
	if h := rec.Header(); rec.Code != 200 || h.Get("Access-Control-Allow-Origin") != "" || h.Get("Vary") != "" {
		t.Errorf("%d %v", rec.Code, h)
	}
}
