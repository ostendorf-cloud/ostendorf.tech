// SPDX-License-Identifier: Apache-2.0

package mail_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
)

// fakeServer is a small SMTP server on 127.0.0.1.
type fakeServer struct {
	ln        net.Listener
	tlsCfg    *tls.Config
	clientTLS *tls.Config
	startTLS  bool // offer STARTTLS
	implicit  bool // speak TLS at once
	failAt    string
	failCode  int
	stall     string // a command that gets no answer

	mu       sync.Mutex
	auth     string
	data     string
	commands []string
}

func newCert(t *testing.T) (*tls.Config, *tls.Config) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	server := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, MinVersion: tls.VersionTLS12}
	return server, &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
}

func startServer(t *testing.T, s *fakeServer) *fakeServer {
	t.Helper()
	s.tlsCfg, s.clientTLS = newCert(t)
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if s.implicit {
		ln = tls.NewListener(ln, s.tlsCfg)
	}
	s.ln = ln
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

func (s *fakeServer) port() int {
	_, p, _ := net.SplitHostPort(s.ln.Addr().String())
	n, _ := strconv.Atoi(p)
	return n
}

func (s *fakeServer) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	r, w := bufio.NewReader(conn), conn
	say := func(format string, a ...any) { _, _ = fmt.Fprintf(w, format+"\r\n", a...) }
	say("220 localhost ready")
	secure := s.implicit
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb := strings.ToUpper(strings.Fields(line + " x")[0])
		s.mu.Lock()
		s.commands = append(s.commands, verb)
		s.mu.Unlock()
		if verb == s.stall {
			time.Sleep(5 * time.Second)
			return
		}
		if verb == s.failAt {
			say("%d refused", s.failCode)
			continue
		}
		switch verb {
		case "EHLO", "HELO":
			say("250-localhost")
			if s.startTLS && !secure {
				say("250-STARTTLS")
			}
			say("250 AUTH PLAIN")
		case "STARTTLS":
			say("220 go ahead")
			tc := tls.Server(conn, s.tlsCfg)
			if err := tc.HandshakeContext(context.Background()); err != nil {
				return
			}
			conn, w, r, secure = tc, tc, bufio.NewReader(tc), true
		case "AUTH":
			raw, _ := base64.StdEncoding.DecodeString(strings.Fields(line)[2])
			s.mu.Lock()
			s.auth = strings.ReplaceAll(string(raw), "\x00", "|")
			s.mu.Unlock()
			say("235 ok")
		case "MAIL", "RCPT":
			say("250 ok")
		case "DATA":
			say("354 go")
			var sb strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil || l == ".\r\n" {
					break
				}
				sb.WriteString(l)
			}
			s.mu.Lock()
			s.data = sb.String()
			s.mu.Unlock()
			say("250 queued")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("500 what")
		}
	}
}

func message() mail.Message {
	return mail.Message{From: "a@example.org", To: []string{"b@example.org"}, ReplyTo: "v@example.com", Subject: "Hi", Body: "Hello"}
}

func sender(t *testing.T, s *fakeServer, security mail.Security, user, pass string) *mail.SMTP {
	t.Helper()
	sm, err := mail.NewSMTP(mail.Config{
		Host: "127.0.0.1", Port: s.port(), Security: security, Username: user, Password: mail.Secret(pass),
		HeloName: "ostendorf.tech", DialTimeout: time.Second, TLS: s.clientTLS,
	})
	if err != nil {
		t.Fatal(err)
	}
	return sm
}

func TestSendOverStartTLSWithAuth(t *testing.T) {
	t.Parallel()
	s := startServer(t, &fakeServer{startTLS: true})
	if err := sender(t, s, mail.StartTLS, "user", "pw").Send(t.Context(), message()); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auth != "|user|pw" || !strings.Contains(s.data, "Reply-To: <v@example.com>") {
		t.Errorf("auth %q data %q", s.auth, s.data)
	}
}

func TestSendOverImplicitTLS(t *testing.T) {
	t.Parallel()
	s := startServer(t, &fakeServer{implicit: true})
	if err := sender(t, s, mail.ImplicitTLS, "", "").Send(t.Context(), message()); err != nil {
		t.Fatal(err)
	}
}

func TestSendPlainOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	s := startServer(t, &fakeServer{})
	if err := sender(t, s, mail.Plain, "", "").Send(t.Context(), message()); err != nil {
		t.Fatalf("plain: %v", err)
	}
	err := sender(t, s, mail.StartTLS, "", "").Send(t.Context(), message())
	if !errors.Is(err, mail.ErrNoStartTLS) {
		t.Errorf("without STARTTLS: %v, want ErrNoStartTLS", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == "" || strings.Count(strings.Join(s.commands, " "), "DATA") != 1 {
		t.Errorf("the refused send reached DATA: %v", s.commands)
	}
}

func TestPlainRefusesCredentials(t *testing.T) {
	t.Parallel()
	_, err := mail.NewSMTP(mail.Config{Host: "h", Port: 25, Security: mail.Plain, Username: "u", Password: "p", HeloName: "x"})
	if err == nil {
		t.Error("plain with credentials accepted")
	}
}

func TestErrorsCarryStageAndCodeOnly(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		failAt, stage string
		code          int
	}{{"MAIL", "mail", 550}, {"RCPT", "rcpt", 553}, {"DATA", "data", 451}, {"AUTH", "auth", 535}} {
		t.Run(tt.stage, func(t *testing.T) {
			t.Parallel()
			s := startServer(t, &fakeServer{startTLS: true, failAt: tt.failAt, failCode: tt.code})
			err := sender(t, s, mail.StartTLS, "user", "secret-pw").Send(t.Context(), message())
			var me *mail.Error
			if !errors.As(err, &me) || me.Stage != tt.stage || me.Code != tt.code {
				t.Fatalf("err = %v", err)
			}
			if strings.Contains(err.Error(), "secret-pw") {
				t.Errorf("error quotes the password: %v", err)
			}
		})
	}
}

func TestDialFailureAndTimeout(t *testing.T) {
	t.Parallel()
	s := startServer(t, &fakeServer{startTLS: true, stall: "EHLO"})
	sm := sender(t, s, mail.StartTLS, "", "")
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := sm.Send(ctx, message())
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("err %v after %v", err, time.Since(start))
	}
	var me *mail.Error
	if !errors.As(err, &me) || me.Stage != "ehlo" {
		t.Errorf("err = %v, want stage ehlo", err)
	}

	_ = s.ln.Close()
	err = sender(t, s, mail.Plain, "", "").Send(t.Context(), message())
	if !errors.As(err, &me) || me.Stage != "dial" {
		t.Errorf("err = %v, want stage dial", err)
	}
}

func TestSecretNeverPrints(t *testing.T) {
	t.Parallel()
	s := mail.Secret("hunter2")
	if got := fmt.Sprintf("%v %+v %#v %s", s, s, s, s); strings.Contains(got, "hunter2") {
		t.Errorf("printed %q", got)
	}
}
