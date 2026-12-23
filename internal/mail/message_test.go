// SPDX-License-Identifier: Apache-2.0

package mail

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func base() Message {
	return Message{From: "ostendorf.tech <no-reply@ostendorf.cloud>", To: []string{"inbox@example.org"}, ReplyTo: "visitor@example.com", Subject: "Hello", Body: "Line one\r\nLine two"}
}

func TestBuildHeadersAndBody(t *testing.T) {
	t.Parallel()
	m := base()
	m.Headers = map[string]string{"Auto-Submitted": "auto-generated"}
	m.Subject = "Kontaktanfrage von Jörg"
	m.Body = "Nachricht: äöü"
	b, err := build(m, time.Unix(1_800_000_000, 0), bytes.NewReader(make([]byte, 16)))
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(b.data))
	if err != nil {
		t.Fatal(err)
	}
	if got := msg.Header.Get("Reply-To"); got != "<visitor@example.com>" {
		t.Errorf("Reply-To = %q", got)
	}
	if got := msg.Header.Get("Auto-Submitted"); got != "auto-generated" {
		t.Errorf("Auto-Submitted = %q", got)
	}
	if got := msg.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != m.Subject {
		t.Errorf("Subject = %q, %v", subject, err)
	}
	if b.from != "no-reply@ostendorf.cloud" || len(b.rcpts) != 1 || b.rcpts[0] != "inbox@example.org" {
		t.Errorf("envelope = %q %v", b.from, b.rcpts)
	}
	raw, _ := io.ReadAll(msg.Body)
	if !strings.Contains(string(raw), "=C3=A4") {
		t.Errorf("body is not quoted-printable: %q", raw)
	}
}

func TestBuildRefusesInjectionAndBadInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit func(m *Message)
	}{
		{"line break in reply to", func(m *Message) { m.ReplyTo = "a@example.com\r\nBcc: x@example.com" }},
		{"line break in subject", func(m *Message) { m.Subject = "x\r\nBcc: x@example.com" }},
		{"lone line feed in subject", func(m *Message) { m.Subject = "x\nBcc: y@example.com" }},
		{"line break in display name", func(m *Message) { m.ReplyTo = "\"A\r\nBcc: x@e.com\" <a@example.com>" }},
		{"two addresses in reply to", func(m *Message) { m.ReplyTo = "a@example.com, b@example.com" }},
		{"non ascii address", func(m *Message) { m.ReplyTo = "jörg@example.com" }},
		{"nul in body", func(m *Message) { m.Body = "a\x00b" }},
		{"invalid utf8 body", func(m *Message) { m.Body = "a\xffb" }},
		{"body too long", func(m *Message) { m.Body = strings.Repeat("a", MaxBodyBytes+1) }},
		{"subject too long", func(m *Message) { m.Subject = strings.Repeat("a", MaxSubjectBytes+1) }},
		{"no recipient", func(m *Message) { m.To = nil }},
		{"reserved extra header", func(m *Message) { m.Headers = map[string]string{"Bcc": "x@example.com"} }},
		{"extra header with break", func(m *Message) { m.Headers = map[string]string{"X-A": "a\r\nB: c"} }},
		{"extra header bad name", func(m *Message) { m.Headers = map[string]string{"X A": "a"} }},
		{"empty from", func(m *Message) { m.From = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := base()
			tt.edit(&m)
			if _, err := Build(m); !errors.Is(err, ErrInvalid) {
				t.Errorf("Build = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestValidAddress(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		"a@example.com": true, "a.b+c@example.co.uk": true,
		"": false, "a": false, "a@": false, "a b@example.com": false, "a@example.com\n": false,
	} {
		if got := ValidAddress(in); got != want {
			t.Errorf("ValidAddress(%q) = %v, want %v", in, got, want)
		}
	}
}
