// SPDX-License-Identifier: Apache-2.0

package mail

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"net/textproto"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Sender sends a message.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Security is how the connection is protected.
type Security int

// The values of Security.
const (
	// StartTLS upgrades the connection and refuses a server that cannot. It is the default.
	StartTLS Security = iota
	// ImplicitTLS speaks TLS from the first byte, as on port 465.
	ImplicitTLS
	// Plain sends without TLS. It is for a local mail catcher and refuses credentials.
	Plain
)

// DefaultDialTimeout bounds the connect.
const DefaultDialTimeout = 5 * time.Second

// Config configures SMTP.
type Config struct {
	Host     string
	Port     int
	Security Security
	// Username and Password enable AUTH. Both are empty for none.
	Username string
	Password Secret
	// HeloName is sent with EHLO.
	HeloName    string
	DialTimeout time.Duration
	// TLS is the base TLS configuration, for tests that trust a test certificate. Nil means the defaults.
	TLS *tls.Config
}

// Secret never prints its value.
type Secret string

// String hides the value.
func (Secret) String() string { return "[redacted]" }

// GoString hides the value.
func (Secret) GoString() string { return "[redacted]" }

// LogValue hides the value.
func (Secret) LogValue() slog.Value { return slog.StringValue("[redacted]") }

// Errors that are not an SMTP reply.
var (
	ErrNoStartTLS = errors.New("mail: server does not offer STARTTLS")
	ErrNoAuth     = errors.New("mail: server offers no usable AUTH mechanism")
	ErrPlainAuth  = errors.New("mail: refusing to authenticate without TLS")
)

// Error is a failed SMTP step. It carries the stage and the reply code, never visitor content.
type Error struct {
	Stage string
	Code  int
	Err   error
}

func (e *Error) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("mail: smtp %s: reply %d", e.Stage, e.Code)
	}
	return "mail: smtp " + e.Stage
}

// Unwrap returns the cause. It is for errors.Is and is not logged by the caller.
func (e *Error) Unwrap() error { return e.Err }

// SMTP sends over SMTP.
type SMTP struct{ cfg Config }

var _ Sender = (*SMTP)(nil)

// NewSMTP checks cfg and returns a sender.
func NewSMTP(cfg Config) (*SMTP, error) {
	switch {
	case cfg.Host == "" || cfg.Port < 1 || cfg.Port > 65535:
		return nil, errors.New("mail: host and port are required")
	case cfg.HeloName == "":
		return nil, errors.New("mail: EHLO name is required")
	case (cfg.Username == "") != (cfg.Password == ""):
		return nil, errors.New("mail: user name and password are set together")
	case cfg.Security == Plain && cfg.Username != "":
		return nil, errors.New("mail: plain SMTP refuses credentials")
	}
	if cfg.DialTimeout <= 0 {
		cfg.DialTimeout = DefaultDialTimeout
	}
	return &SMTP{cfg: cfg}, nil
}

func wrap(stage string, err error) error {
	var tp *textproto.Error
	if errors.As(err, &tp) {
		return &Error{Stage: stage, Code: tp.Code, Err: err}
	}
	return &Error{Stage: stage, Err: err}
}

// Send delivers m. ctx bounds the whole exchange.
func (s *SMTP) Send(ctx context.Context, m Message) error {
	b, err := build(m, time.Now(), rand.Reader)
	if err != nil {
		return err
	}
	cfg := s.cfg
	tlsCfg := &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}
	if cfg.TLS != nil {
		tlsCfg = cfg.TLS.Clone()
		tlsCfg.ServerName = cfg.Host
	}

	dialCtx, cancel := context.WithTimeout(ctx, cfg.DialTimeout)
	conn, err := (&net.Dialer{}).DialContext(dialCtx, "tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	cancel()
	if err != nil {
		return wrap("dial", err)
	}
	// A done context closes the connection, which ends every blocked read.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	var c *smtp.Client
	secure := false
	if cfg.Security == ImplicitTLS {
		tc := tls.Client(conn, tlsCfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			_ = conn.Close()
			return wrap("tls", err)
		}
		c, err = smtp.NewClient(tc, cfg.Host)
		secure = true
	} else {
		c, err = smtp.NewClient(conn, cfg.Host)
	}
	if err != nil {
		_ = conn.Close()
		return wrap("greeting", err)
	}
	defer func() { _ = c.Close() }()

	if err := c.Hello(cfg.HeloName); err != nil {
		return wrap("ehlo", err)
	}
	if cfg.Security == StartTLS {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return &Error{Stage: "starttls", Err: ErrNoStartTLS}
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			return wrap("starttls", err)
		}
		secure = true
	}
	if cfg.Username != "" {
		if !secure {
			return &Error{Stage: "auth", Err: ErrPlainAuth}
		}
		auth, err := chooseAuth(c, cfg.Host, cfg.Username, string(cfg.Password))
		if err != nil {
			return &Error{Stage: "auth", Err: err}
		}
		if err := c.Auth(auth); err != nil {
			return wrap("auth", err)
		}
	}
	if err := c.Mail(b.from); err != nil {
		return wrap("mail", err)
	}
	for _, r := range b.rcpts {
		if err := c.Rcpt(r); err != nil {
			return wrap("rcpt", err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return wrap("data", err)
	}
	if _, err := w.Write(b.data); err != nil {
		return wrap("data", err)
	}
	if err := w.Close(); err != nil {
		return wrap("data", err)
	}
	_ = c.Quit()
	return nil
}

func chooseAuth(c *smtp.Client, host, user, pass string) (smtp.Auth, error) {
	_, params := c.Extension("AUTH")
	if slices.Contains(strings.Fields(strings.ToUpper(params)), "PLAIN") {
		return smtp.PlainAuth("", user, pass, host), nil
	}
	return nil, ErrNoAuth
}
