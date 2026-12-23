// SPDX-License-Identifier: Apache-2.0

package api

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	apimail "github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
)

// Limits of the fields in runes.
const (
	maxNameRunes    = 200
	maxEmailRunes   = 254
	maxMessageRunes = 5000
)

// Validation codes.
const (
	codeRequired      = "required"
	codeTooLong       = "too_long"
	codeInvalidChars  = "invalid_chars"
	codeNonASCIIEmail = "non_ascii_email"
	codeInvalid       = "invalid"
)

type contactFields struct{ name, email, message string }

// normalize trims the fields and makes every line break of the message a line feed.
func normalize(name, email, message string) contactFields {
	message = strings.ReplaceAll(message, "\r\n", "\n")
	message = strings.ReplaceAll(message, "\r", "\n")
	return contactFields{strings.TrimSpace(name), strings.TrimSpace(email), strings.TrimSpace(message)}
}

// validate returns a code per bad field, or nil.
func (f contactFields) validate() map[string]string {
	errs := map[string]string{}
	if c := checkText(f.name, maxNameRunes, false); c != "" {
		errs["name"] = c
	}
	if c := checkEmail(f.email); c != "" {
		errs["email"] = c
	}
	if c := checkText(f.message, maxMessageRunes, true); c != "" {
		errs["message"] = c
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

func checkText(s string, maxRunes int, multiline bool) string {
	switch {
	case blank(s):
		return codeRequired
	case utf8.RuneCountInString(s) > maxRunes:
		return codeTooLong
	case badChars(s, multiline):
		return codeInvalidChars
	}
	return ""
}

func checkEmail(s string) string {
	if c := checkText(s, maxEmailRunes, false); c != "" {
		return c
	}
	for _, r := range s {
		if r > unicode.MaxASCII {
			return codeNonASCIIEmail
		}
	}
	parsed, err := mail.ParseAddress(s)
	if err != nil || parsed.Name != "" || parsed.Address != s || !apimail.ValidAddress(s) {
		return codeInvalid
	}
	return ""
}

// blank is true for a string with nothing a person can see.
func blank(s string) bool {
	for _, r := range s {
		switch {
		case unicode.IsSpace(r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Zl, r), unicode.Is(unicode.Zp, r):
		case unicode.Is(unicode.Mn, r), r >= '︀' && r <= '️', r >= 0xe0100 && r <= 0xe01ef:
		case r == 'ᅟ', r == 'ᅠ', r == 'ㅤ', r == 'ﾠ', r == '⠀', r == '឴', r == '឵', r == '͏':
		default:
			return false
		}
	}
	return true
}

// badChars is true for invalid UTF-8, control characters (a message may hold line feeds and
// tabs) and invisible format characters other than the joiners of emoji and some scripts.
func badChars(s string, multiline bool) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for _, r := range s {
		if multiline && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) {
			return true
		}
		if r == '‌' || r == '‍' {
			continue
		}
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return true
		}
	}
	return false
}
