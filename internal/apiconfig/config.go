// SPDX-License-Identifier: Apache-2.0

// Package apiconfig loads and validates the configuration of the API from the environment,
// once, in main. Every problem is collected and returned together.
//
// The SMTP password is the only secret. It is held as a mail.Secret, which never prints its
// value, and no error quotes a refused value.
package apiconfig

import (
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/clientip"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/envconf"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
	apimail "github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
)

// Defaults of the variables that have one.
const (
	DefaultListenAddr          = ":8080"
	DefaultAdminListenAddr     = ":8081"
	DefaultLogLevel            = "info"
	DefaultSiteURL             = "https://ostendorf.tech"
	DefaultFeedRefreshInterval = 5 * time.Minute
	DefaultSMTPPort            = 587
	DefaultContactFrom         = "ostendorf.tech <no-reply@ostendorf.cloud>"
	DefaultContactBurst        = 5
	DefaultContactPer          = 10 * time.Minute
)

// ImplicitTLSPort is the SMTP port that speaks TLS from the first byte.
const ImplicitTLSPort = 465

// Operator holds the facts of the operator of the site.
type Operator struct {
	Name  string
	City  string
	Email string
	Phone string
}

// Config is the whole configuration of the API.
type Config struct {
	ListenAddr      string
	AdminListenAddr string
	LogLevel        slog.Level
	// SiteURL is the public origin of the site. Its host binds the proofs of work and names
	// this server in EHLO; its origin is the trusted origin of the contact form.
	SiteURL *url.URL
	// APIURL is the public origin of the API when it has a host of its own. Nil means the API
	// shares the host of the site, and no answer carries a CORS header.
	APIURL *url.URL
	// TrustedProxies are the proxies whose X-Forwarded-For is believed.
	TrustedProxies []netip.Prefix

	// FeedURL is the feed service. Empty means no feed: the list is always empty.
	FeedURL             string
	FeedRefreshInterval time.Duration

	// SMTP is nil when SMTP_HOST is unset: the contact form is off.
	SMTP        *apimail.Config
	ContactTo   string
	ContactFrom string
	// ContactBurst mails per ContactPer for one client address.
	ContactBurst int
	ContactPer   time.Duration

	Operator Operator
}

// Load reads the configuration. getenv is os.Getenv in main.
func Load(getenv func(string) string) (Config, error) {
	l := envconf.New(getenv)
	var problems []error
	fail := func(key, format string, args ...any) {
		problems = append(problems, fmt.Errorf("apiconfig: "+key+": "+format, args...))
	}

	logLevelName := l.String("LOG_LEVEL", DefaultLogLevel)
	level, err := logging.Level(logLevelName)
	if err != nil {
		fail("LOG_LEVEL", "must be debug, info, warn or error")
	}
	cfg := Config{
		ListenAddr:          l.String("LISTEN_ADDR", DefaultListenAddr),
		AdminListenAddr:     l.String("ADMIN_ADDR", DefaultAdminListenAddr),
		LogLevel:            level,
		SiteURL:             l.URL("SITE_URL", DefaultSiteURL),
		FeedRefreshInterval: l.Duration("FEED_REFRESH_INTERVAL", DefaultFeedRefreshInterval, time.Minute, 24*time.Hour),
		ContactBurst:        l.Int("CONTACT_RATE_LIMIT_BURST", DefaultContactBurst, 1, 100_000),
		ContactPer:          l.Duration("CONTACT_RATE_LIMIT_PER", DefaultContactPer, time.Second, 24*time.Hour),
	}
	if cfg.ListenAddr == cfg.AdminListenAddr {
		fail("ADMIN_ADDR", "must differ from LISTEN_ADDR")
	}

	if l.String("API_URL", "") != "" {
		if u := l.URL("API_URL", ""); u != nil {
			switch {
			case u.Path != "":
				fail("API_URL", "must not contain a path (the value is not shown)")
			case cfg.SiteURL != nil && strings.EqualFold(u.Host, cfg.SiteURL.Host):
				fail("API_URL", "must name another host than SITE_URL, or stay unset when both share one")
			default:
				cfg.APIURL = u
			}
		}
	}

	if raw := strings.Join(l.List("TRUSTED_PROXIES"), ","); raw != "" {
		cfg.TrustedProxies, err = clientip.ParseCIDRs(raw)
		if err != nil {
			fail("TRUSTED_PROXIES", "%v", err)
		}
	}

	if l.String("FEED_URL", "") != "" {
		if u := l.URL("FEED_URL", ""); u != nil {
			cfg.FeedURL = u.String()
		}
	}

	to := l.Required("CONTACT_TO")
	if to != "" {
		a, err := mail.ParseAddress(to)
		if err != nil || !apimail.ValidAddress(to) {
			fail("CONTACT_TO", "must be one email address (the value is not shown)")
		} else {
			cfg.ContactTo = a.String()
		}
	}
	from := l.String("CONTACT_FROM", DefaultContactFrom)
	if a, err := mail.ParseAddress(from); err != nil || !apimail.ValidAddress(from) {
		fail("CONTACT_FROM", "must be one email address, with or without a name (the value is not shown)")
	} else {
		cfg.ContactFrom = a.String()
	}

	cfg.SMTP = loadSMTP(l, cfg.SiteURL, fail)

	cfg.Operator = Operator{
		Name:  l.Required("OPERATOR_NAME"),
		City:  l.Required("OPERATOR_CITY"),
		Phone: l.String("OPERATOR_PHONE", ""),
	}
	if email := l.Required("OPERATOR_EMAIL"); email != "" {
		if a, err := mail.ParseAddress(email); err != nil || a.Name != "" || !apimail.ValidAddress(email) {
			fail("OPERATOR_EMAIL", "must be one plain email address (the value is not shown)")
		} else {
			cfg.Operator.Email = a.Address
		}
	}

	if err := errors.Join(append(problems, l.Err())...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func loadSMTP(l *envconf.Loader, site *url.URL, fail func(key, format string, args ...any)) *apimail.Config {
	host := l.String("SMTP_HOST", "")
	port := l.Int("SMTP_PORT", DefaultSMTPPort, 1, 65535)
	plain := l.Bool("SMTP_PLAIN", false)
	user := l.SecretOrFile("SMTP_USERNAME")
	pass := l.SecretOrFile("SMTP_PASSWORD")
	if (user == "") != (pass == "") {
		fail("SMTP_PASSWORD", "and SMTP_USERNAME are set together or not at all")
	}
	if plain && (user != "" || pass != "") {
		fail("SMTP_PLAIN", "cannot be combined with a user name or password")
	}
	if plain && port == ImplicitTLSPort {
		fail("SMTP_PLAIN", "cannot be combined with port %d, which speaks TLS", ImplicitTLSPort)
	}
	if host == "" {
		return nil
	}
	if strings.ContainsAny(host, " /@\\") {
		fail("SMTP_HOST", "must be a host name or address (the value is not shown)")
	}
	cfg := &apimail.Config{
		Host:        host,
		Port:        port,
		Username:    user,
		Password:    apimail.Secret(pass),
		DialTimeout: apimail.DefaultDialTimeout,
	}
	if site != nil {
		cfg.HeloName = site.Hostname()
	}
	switch {
	case plain:
		cfg.Security = apimail.Plain
	case port == ImplicitTLSPort:
		cfg.Security = apimail.ImplicitTLS
	default:
		cfg.Security = apimail.StartTLS
	}
	return cfg
}

// SMTPAddr is host:port of the mail server, for the log.
func (c Config) SMTPAddr() string {
	if c.SMTP == nil {
		return ""
	}
	return c.SMTP.Host + ":" + strconv.Itoa(c.SMTP.Port)
}
