// SPDX-License-Identifier: Apache-2.0

package apiconfig_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apiconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
)

func required(extra map[string]string) func(string) string {
	env := map[string]string{
		"CONTACT_TO":     "inbox@example.org",
		"OPERATOR_NAME":  "Muster GmbH",
		"OPERATOR_CITY":  "Musterstadt",
		"OPERATOR_EMAIL": "kontakt@example.org",
	}
	for k, v := range extra {
		env[k] = v
	}
	return func(k string) string { return env[k] }
}

func TestDefaults(t *testing.T) {
	t.Parallel()
	cfg, err := apiconfig.Load(required(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":8080" || cfg.AdminListenAddr != ":8081" || cfg.LogLevel != slog.LevelInfo {
		t.Errorf("addresses %q %q level %v", cfg.ListenAddr, cfg.AdminListenAddr, cfg.LogLevel)
	}
	if cfg.SiteURL.String() != "https://ostendorf.tech" || cfg.FeedURL != "" || cfg.FeedRefreshInterval != 5*time.Minute {
		t.Errorf("site %v feed %q %v", cfg.SiteURL, cfg.FeedURL, cfg.FeedRefreshInterval)
	}
	if cfg.SMTP != nil || len(cfg.TrustedProxies) != 0 {
		t.Errorf("smtp %v proxies %v", cfg.SMTP, cfg.TrustedProxies)
	}
	if cfg.ContactFrom != `"ostendorf.tech" <no-reply@ostendorf.cloud>` || cfg.ContactTo != "<inbox@example.org>" {
		t.Errorf("from %q to %q", cfg.ContactFrom, cfg.ContactTo)
	}
	if cfg.ContactBurst != 5 || cfg.ContactPer != 10*time.Minute {
		t.Errorf("limit %d per %v", cfg.ContactBurst, cfg.ContactPer)
	}
	if cfg.Operator.Phone != "" || cfg.Operator.Email != "kontakt@example.org" {
		t.Errorf("operator %+v", cfg.Operator)
	}
}

func TestValidValues(t *testing.T) {
	t.Parallel()
	cfg, err := apiconfig.Load(required(map[string]string{
		"LISTEN_ADDR": "127.0.0.1:9000", "ADMIN_ADDR": "127.0.0.1:9001", "LOG_LEVEL": "debug",
		"SITE_URL": "http://localhost:3000", "TRUSTED_PROXIES": "10.0.0.0/8, 192.168.0.1",
		"FEED_URL": "http://feed:8080/", "FEED_REFRESH_INTERVAL": "1h",
		"SMTP_HOST": "mail.example.org", "SMTP_PORT": "2525", "SMTP_USERNAME": "u", "SMTP_PASSWORD": "p",
		"CONTACT_FROM": "no-reply@example.org", "CONTACT_RATE_LIMIT_BURST": "7", "CONTACT_RATE_LIMIT_PER": "1h",
		"OPERATOR_PHONE": "+49 1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:9000" || cfg.LogLevel != slog.LevelDebug || len(cfg.TrustedProxies) != 2 {
		t.Errorf("cfg %+v", cfg)
	}
	if cfg.FeedURL != "http://feed:8080" || cfg.FeedRefreshInterval != time.Hour {
		t.Errorf("feed %q %v", cfg.FeedURL, cfg.FeedRefreshInterval)
	}
	s := cfg.SMTP
	if s == nil || s.Host != "mail.example.org" || s.Port != 2525 || s.Security != mail.StartTLS ||
		s.Username != "u" || s.HeloName != "localhost" {
		t.Errorf("smtp %+v", s)
	}
	if cfg.ContactBurst != 7 || cfg.ContactPer != time.Hour || cfg.Operator.Phone != "+49 1" {
		t.Errorf("cfg %+v", cfg)
	}
}

func TestSecurityMode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want mail.Security
	}{
		{"default starttls", map[string]string{"SMTP_HOST": "h"}, mail.StartTLS},
		{"465 is implicit tls", map[string]string{"SMTP_HOST": "h", "SMTP_PORT": "465"}, mail.ImplicitTLS},
		{"plain on request", map[string]string{"SMTP_HOST": "h", "SMTP_PORT": "1025", "SMTP_PLAIN": "true"}, mail.Plain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := apiconfig.Load(required(tt.env))
			if err != nil || cfg.SMTP.Security != tt.want {
				t.Fatalf("err %v cfg %+v", err, cfg.SMTP)
			}
		})
	}
}

func TestInvalidValuesNameTheVariable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"log level", map[string]string{"LOG_LEVEL": "loud"}, "LOG_LEVEL"},
		{"site url", map[string]string{"SITE_URL": "ftp://x"}, "SITE_URL"},
		{"same addresses", map[string]string{"LISTEN_ADDR": ":1", "ADMIN_ADDR": ":1"}, "ADMIN_ADDR"},
		{"proxy list", map[string]string{"TRUSTED_PROXIES": "nope"}, "TRUSTED_PROXIES"},
		{"proxy covers all", map[string]string{"TRUSTED_PROXIES": "0.0.0.0/0"}, "TRUSTED_PROXIES"},
		{"feed url", map[string]string{"FEED_URL": "feed:8080"}, "FEED_URL"},
		{"refresh too short", map[string]string{"FEED_REFRESH_INTERVAL": "10s"}, "FEED_REFRESH_INTERVAL"},
		{"refresh too long", map[string]string{"FEED_REFRESH_INTERVAL": "25h"}, "FEED_REFRESH_INTERVAL"},
		{"refresh garbage", map[string]string{"FEED_REFRESH_INTERVAL": "soon"}, "FEED_REFRESH_INTERVAL"},
		{"port zero", map[string]string{"SMTP_PORT": "0"}, "SMTP_PORT"},
		{"port too high", map[string]string{"SMTP_PORT": "70000"}, "SMTP_PORT"},
		{"plain not a bool", map[string]string{"SMTP_PLAIN": "maybe"}, "SMTP_PLAIN"},
		{"user without password", map[string]string{"SMTP_HOST": "h", "SMTP_USERNAME": "u"}, "SMTP_PASSWORD"},
		{"plain with credentials", map[string]string{"SMTP_HOST": "h", "SMTP_PLAIN": "true", "SMTP_USERNAME": "u", "SMTP_PASSWORD": "p"}, "SMTP_PLAIN"},
		{"plain on 465", map[string]string{"SMTP_HOST": "h", "SMTP_PORT": "465", "SMTP_PLAIN": "true"}, "SMTP_PLAIN"},
		{"smtp host with path", map[string]string{"SMTP_HOST": "h/x"}, "SMTP_HOST"},
		{"contact to", map[string]string{"CONTACT_TO": "not an address"}, "CONTACT_TO"},
		{"contact from", map[string]string{"CONTACT_FROM": "x"}, "CONTACT_FROM"},
		{"burst zero", map[string]string{"CONTACT_RATE_LIMIT_BURST": "0"}, "CONTACT_RATE_LIMIT_BURST"},
		{"burst too high", map[string]string{"CONTACT_RATE_LIMIT_BURST": "100001"}, "CONTACT_RATE_LIMIT_BURST"},
		{"per too short", map[string]string{"CONTACT_RATE_LIMIT_PER": "500ms"}, "CONTACT_RATE_LIMIT_PER"},
		{"per too long", map[string]string{"CONTACT_RATE_LIMIT_PER": "25h"}, "CONTACT_RATE_LIMIT_PER"},
		{"operator email", map[string]string{"OPERATOR_EMAIL": "nope"}, "OPERATOR_EMAIL"},
		{"operator email with name", map[string]string{"OPERATOR_EMAIL": "A <a@example.org>"}, "OPERATOR_EMAIL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := apiconfig.Load(required(tt.env))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to name %s", err, tt.want)
			}
		})
	}
}

func TestRequiredVariables(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"CONTACT_TO", "OPERATOR_NAME", "OPERATOR_CITY", "OPERATOR_EMAIL"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			_, err := apiconfig.Load(required(map[string]string{key: ""}))
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestSeveralProblemsTogether(t *testing.T) {
	t.Parallel()
	_, err := apiconfig.Load(func(k string) string { return map[string]string{"LOG_LEVEL": "loud", "SMTP_PORT": "x"}[k] })
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"LOG_LEVEL", "SMTP_PORT", "CONTACT_TO", "OPERATOR_NAME", "OPERATOR_CITY", "OPERATOR_EMAIL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %s: %v", want, err)
		}
	}
}

func TestSecretFilesAndSecrecy(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	userFile, passFile := filepath.Join(dir, "user"), filepath.Join(dir, "pass")
	if err := os.WriteFile(userFile, []byte("filed-user\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(passFile, []byte("filed-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := apiconfig.Load(required(map[string]string{"SMTP_HOST": "h", "SMTP_USERNAME_FILE": userFile, "SMTP_PASSWORD_FILE": passFile}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SMTP.Username != "filed-user" || string(cfg.SMTP.Password) != "filed-secret" {
		t.Errorf("secrets not read from the files")
	}
	if got := strings.Join([]string{cfg.SMTP.Password.String()}, ""); strings.Contains(got, "filed-secret") {
		t.Error("the password prints")
	}

	_, err = apiconfig.Load(required(map[string]string{"SMTP_HOST": "h", "SMTP_USERNAME": "u", "SMTP_PASSWORD": "direct-secret", "SMTP_PASSWORD_FILE": passFile}))
	if err == nil || !strings.Contains(err.Error(), "SMTP_PASSWORD") || strings.Contains(err.Error(), "direct-secret") || strings.Contains(err.Error(), "filed-secret") {
		t.Errorf("both set: %v", err)
	}
	_, err = apiconfig.Load(required(map[string]string{"SMTP_HOST": "h", "SMTP_USERNAME": "u", "SMTP_PASSWORD_FILE": filepath.Join(dir, "missing")}))
	if err == nil || !strings.Contains(err.Error(), "SMTP_PASSWORD") || strings.Contains(err.Error(), dir) {
		t.Errorf("missing file: %v", err)
	}
}

func TestAPIURL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, value, want, problem string
	}{
		{"unset", "", "", ""},
		{"own host", "https://api.ostendorf.tech/", "https://api.ostendorf.tech", ""},
		{"path", "https://api.ostendorf.tech/api", "", "API_URL: must not contain a path"},
		{"host of the site", "https://Ostendorf.tech", "", "API_URL: must name another host than SITE_URL"},
		{"no scheme", "api.ostendorf.tech", "", "must start with http:// or https://"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := apiconfig.Load(required(map[string]string{"API_URL": tt.value}))
			if tt.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tt.problem) {
					t.Fatalf("error %v, want %q", err, tt.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if cfg.APIURL != nil {
				got = cfg.APIURL.String()
			}
			if got != tt.want {
				t.Errorf("api url %q, want %q", got, tt.want)
			}
		})
	}
}
