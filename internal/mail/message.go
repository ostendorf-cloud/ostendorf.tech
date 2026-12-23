// SPDX-License-Identifier: Apache-2.0

// Package mail builds a plain text message and sends it over SMTP. It checks every header
// value for line breaks and control characters, so a visitor cannot inject a header.
package mail

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits of a message.
const (
	MaxSubjectBytes     = 255
	MaxBodyBytes        = 256 << 10
	MaxRecipients       = 20
	MaxHeaders          = 20
	MaxHeaderValueBytes = 900
	MaxAddressBytes     = 254
	MaxLocalPartBytes   = 64
	hardLineBytes       = 998
)

// ErrInvalid is wrapped by every error about the content of a message.
var ErrInvalid = errors.New("mail: invalid message")

// Message is one mail.
type Message struct {
	From    string
	To      []string
	ReplyTo string
	Subject string
	Body    string
	// Headers are extra headers. Headers the builder sets are refused.
	Headers map[string]string
}

var reserved = map[string]bool{
	"From": true, "To": true, "Cc": true, "Bcc": true, "Reply-To": true, "Sender": true,
	"Subject": true, "Date": true, "Message-Id": true, "Mime-Version": true,
	"Content-Type": true, "Content-Transfer-Encoding": true, "Return-Path": true,
}

func invalid(field, rule string) error {
	return fmt.Errorf("%w: %s %s", ErrInvalid, field, rule)
}

// checkText refuses invalid UTF-8, control characters and invisible format characters.
func checkText(field, s string) error {
	if !utf8.ValidString(s) {
		return invalid(field, "is not valid UTF-8")
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			return invalid(field, "contains a control character")
		}
		if unicode.Is(unicode.Cf, r) && r != '‌' && r != '‍' {
			return invalid(field, "contains a format character")
		}
	}
	return nil
}

func parseAddress(field, raw string) (*mail.Address, error) {
	if err := checkText(field, raw); err != nil {
		return nil, err
	}
	if raw == "" {
		return nil, invalid(field, "is empty")
	}
	if len(raw) > 2*MaxAddressBytes {
		return nil, invalid(field, "is too long")
	}
	a, err := mail.ParseAddress(raw)
	if err != nil {
		return nil, invalid(field, "is not a single address")
	}
	if len(a.Address) > MaxAddressBytes || !isASCII(a.Address) || strings.ContainsAny(a.Address, " \"(),:;<>[\\]") {
		return nil, invalid(field, "is not a plain ASCII address")
	}
	if local, _, _ := strings.Cut(a.Address, "@"); len(local) > MaxLocalPartBytes {
		return nil, invalid(field, "has too long a local part")
	}
	return a, checkText(field, a.Name)
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// ValidAddress reports whether raw is one plain address, as Build accepts it.
func ValidAddress(raw string) bool {
	_, err := parseAddress("address", raw)
	return err == nil
}

type built struct {
	from  string
	rcpts []string
	data  []byte
}

// Build returns the wire form of m.
func Build(m Message) ([]byte, error) {
	b, err := build(m, time.Now(), rand.Reader)
	return b.data, err
}

func build(m Message, now time.Time, random io.Reader) (built, error) {
	from, err := parseAddress("From", m.From)
	if err != nil {
		return built{}, err
	}
	if len(m.To) == 0 || len(m.To) > MaxRecipients {
		return built{}, invalid("To", fmt.Sprintf("needs one to %d addresses", MaxRecipients))
	}
	to := make([]*mail.Address, len(m.To))
	for i, raw := range m.To {
		if to[i], err = parseAddress("To", raw); err != nil {
			return built{}, err
		}
	}
	var replyTo *mail.Address
	if m.ReplyTo != "" {
		if replyTo, err = parseAddress("Reply-To", m.ReplyTo); err != nil {
			return built{}, err
		}
	}
	if err := checkText("Subject", m.Subject); err != nil {
		return built{}, err
	}
	if len(m.Subject) > MaxSubjectBytes {
		return built{}, invalid("Subject", "is too long")
	}
	if !utf8.ValidString(m.Body) || strings.ContainsRune(m.Body, 0) {
		return built{}, invalid("Body", "is not UTF-8 text")
	}
	if len(m.Body) > MaxBodyBytes {
		return built{}, invalid("Body", "is too long")
	}
	extra, err := extraHeaders(m.Headers)
	if err != nil {
		return built{}, err
	}
	var id [16]byte
	if _, err := io.ReadFull(random, id[:]); err != nil {
		return built{}, fmt.Errorf("mail: message id: %w", err)
	}
	_, domain, _ := strings.Cut(from.Address, "@")

	type header struct{ name, value string }
	headers := []header{{"From", formatAddress(from)}, {"To", joinAddresses(to)}}
	if replyTo != nil {
		headers = append(headers, header{"Reply-To", formatAddress(replyTo)})
	}
	headers = append(headers,
		header{"Subject", mime.QEncoding.Encode("utf-8", m.Subject)},
		header{"Date", now.UTC().Format(time.RFC1123Z)},
		header{"Message-ID", "<" + hex.EncodeToString(id[:]) + "@" + domain + ">"},
		header{"MIME-Version", "1.0"},
		header{"Content-Type", "text/plain; charset=utf-8"},
		header{"Content-Transfer-Encoding", "quoted-printable"},
	)
	for _, name := range slices.Sorted(mapsKeys(extra)) {
		headers = append(headers, header{name, extra[name]})
	}
	var buf bytes.Buffer
	for _, h := range headers {
		if strings.ContainsAny(h.value, "\r\n\x00") || len(h.name)+2+len(h.value) > hardLineBytes {
			return built{}, invalid(h.name, "contains a line break or is too long")
		}
		buf.WriteString(h.name + ": " + h.value + "\r\n")
	}
	buf.WriteString("\r\n")
	qp := quotedprintable.NewWriter(&buf)
	body := strings.ReplaceAll(strings.ReplaceAll(m.Body, "\r\n", "\n"), "\r", "\n")
	if _, err := qp.Write([]byte(body)); err != nil {
		return built{}, fmt.Errorf("mail: encode body: %w", err)
	}
	if err := qp.Close(); err != nil {
		return built{}, fmt.Errorf("mail: encode body: %w", err)
	}
	rcpts := make([]string, len(to))
	for i, a := range to {
		rcpts[i] = a.Address
	}
	return built{from: from.Address, rcpts: rcpts, data: buf.Bytes()}, nil
}

func mapsKeys(m map[string]string) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func joinAddresses(list []*mail.Address) string {
	parts := make([]string, len(list))
	for i, a := range list {
		parts[i] = formatAddress(a)
	}
	return strings.Join(parts, ", ")
}

// formatAddress writes the display name as an encoded word when it is not plain ASCII.
func formatAddress(a *mail.Address) string {
	if isASCII(a.Name) {
		return a.String()
	}
	return mime.QEncoding.Encode("utf-8", a.Name) + " <" + a.Address + ">"
}

func extraHeaders(in map[string]string) (map[string]string, error) {
	if len(in) > MaxHeaders {
		return nil, invalid("Headers", "has too many entries")
	}
	out := make(map[string]string, len(in))
	for name, value := range in {
		canonical := textproto.CanonicalMIMEHeaderKey(name)
		if name == "" || strings.ContainsFunc(name, func(r rune) bool {
			return r > unicode.MaxASCII || r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			return nil, invalid("Headers", "has an invalid name")
		}
		if reserved[canonical] {
			return nil, invalid("Headers", "names a header the builder sets")
		}
		if _, dup := out[canonical]; dup {
			return nil, invalid("Headers", "names a header twice")
		}
		if err := checkText(canonical, value); err != nil {
			return nil, err
		}
		if len(value) > MaxHeaderValueBytes {
			return nil, invalid(canonical, "is too long")
		}
		out[canonical] = mime.QEncoding.Encode("utf-8", value)
	}
	return out, nil
}
