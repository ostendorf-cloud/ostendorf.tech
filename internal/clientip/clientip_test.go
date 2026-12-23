// SPDX-License-Identifier: Apache-2.0

package clientip_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/clientip"
)

func TestResolve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted string
		peer    string
		xff     []string
		want    string
	}{
		{"no proxy uses the peer", "", "203.0.113.7:4000", nil, "203.0.113.7"},
		{"no proxy ignores the header", "", "203.0.113.7:4000", []string{"198.51.100.1"}, "203.0.113.7"},
		{"trusted proxy with one entry", "10.0.0.0/8", "10.0.0.2:1", []string{"198.51.100.1"}, "198.51.100.1"},
		{"trusted proxy without header", "10.0.0.0/8", "10.0.0.2:1", nil, "10.0.0.2"},
		{"several entries take the right most untrusted", "10.0.0.0/8", "10.0.0.2:1", []string{"1.1.1.1, 198.51.100.1, 10.0.0.9"}, "198.51.100.1"},
		{"several header lines", "10.0.0.0/8", "10.0.0.2:1", []string{"1.1.1.1", "198.51.100.1,10.0.0.9"}, "198.51.100.1"},
		{"client forges a left entry", "10.0.0.0/8", "10.0.0.2:1", []string{"9.9.9.9, 198.51.100.1"}, "198.51.100.1"},
		{"untrusted peer forges the header", "10.0.0.0/8", "203.0.113.7:4000", []string{"10.0.0.1"}, "203.0.113.7"},
		{"single address entry", "10.0.0.2", "10.0.0.2:1", []string{"198.51.100.1"}, "198.51.100.1"},
		{"malformed entry stops the walk", "10.0.0.0/8", "10.0.0.2:1", []string{"1.1.1.1, garbage"}, "10.0.0.2"},
		{"ipv6 peer", "", "[2001:db8::1]:80", nil, "2001:db8::1"},
		{"ipv4 mapped in header", "10.0.0.0/8", "10.0.0.2:1", []string{"::ffff:198.51.100.1"}, "198.51.100.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			prefixes, err := clientip.ParseCIDRs(tt.trusted)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = tt.peer
			for _, v := range tt.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			if got := clientip.NewResolver(prefixes).Resolve(req).String(); got != tt.want {
				t.Errorf("Resolve = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestKeyGroupsIPv6By64(t *testing.T) {
	t.Parallel()
	resolve := func(peer string) string {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.RemoteAddr = peer
		return clientip.Key(clientip.NewResolver(nil).Resolve(req))
	}
	if a, b := resolve("[2001:db8:1:2:aaaa::1]:1"), resolve("[2001:db8:1:2:bbbb::9]:1"); a != b || a != "2001:db8:1:2::/64" {
		t.Errorf("keys %q and %q", a, b)
	}
	if a, b := resolve("[2001:db8:1:2::1]:1"), resolve("[2001:db8:1:3::1]:1"); a == b {
		t.Errorf("different /64 share key %q", a)
	}
	if got := resolve("192.0.2.1:9"); got != "192.0.2.1" {
		t.Errorf("ipv4 key %q", got)
	}
	if got := resolve("nonsense"); got != "invalid" {
		t.Errorf("unreadable peer key %q", got)
	}
}

func TestParseCIDRs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, raw string
		n         int
		bad       bool
	}{
		{"empty", "", 0, false},
		{"list with spaces", " 10.0.0.0/8 , 192.168.1.1,, ::1 ", 3, false},
		{"not an address", "10.0.0.0/8, nope", 0, true},
		{"bad prefix", "10.0.0.0/33", 0, true},
		{"covers everything", "0.0.0.0/0", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := clientip.ParseCIDRs(tt.raw)
			if (err != nil) != tt.bad || len(got) != tt.n {
				t.Fatalf("got %d prefixes, err %v", len(got), err)
			}
			if err != nil && strings.Contains(err.Error(), "nope") {
				t.Errorf("error quotes the value: %v", err)
			}
		})
	}
}
