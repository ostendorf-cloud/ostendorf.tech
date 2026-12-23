// SPDX-License-Identifier: Apache-2.0

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apigen"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/pow"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
)

// preflight runs the checks that come before the body is decoded by the generated code, in
// order: origin, configured, content type, body (cap, unknown fields refused).
func (s *Server) preflight(r *http.Request) error {
	if err := s.origin.Check(r); err != nil {
		return problem.Forbidden("cross_origin", "the request comes from another origin")
	}
	if !s.configured() {
		return notConfigured()
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return &problem.Error{Code: "unsupported_media_type", Status: http.StatusUnsupportedMediaType, Title: "Unsupported media type", Detail: "the content type must be application/json"}
	}
	raw, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		return &problem.Error{Code: "body_too_large", Status: http.StatusRequestEntityTooLarge, Title: "Request too large", Detail: "the body is larger than 64 KiB"}
	case err != nil:
		return problem.Invalid("invalid_body", nil)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var probe apigen.ContactRequest
	if err := dec.Decode(&probe); err != nil || dec.More() {
		return problem.Invalid("invalid_body", nil)
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	return nil
}

func notConfigured() *problem.Error {
	return problem.Unavailable("not_configured", "the contact form is not available")
}

// GetContactChallenge hands out a proof of work challenge.
func (s *Server) GetContactChallenge(_ context.Context, _ apigen.GetContactChallengeRequestObject) (apigen.GetContactChallengeResponseObject, error) {
	if s.pow == nil {
		return nil, notConfigured()
	}
	c, err := s.pow.Create()
	if err != nil {
		return nil, err
	}
	cc := cacheNothing
	return apigen.GetContactChallenge200JSONResponse{
		Body: apigen.Challenge{
			Algorithm: apigen.ChallengeAlgorithm(c.Algorithm), Challenge: c.Challenge, Maxnumber: c.MaxNumber,
			Salt: c.Salt, Signature: c.Signature,
		},
		Headers: apigen.GetContactChallenge200ResponseHeaders{CacheControl: &cc},
	}, nil
}

// SendContact checks a submission and sends it as a mail. The checks after the preflight run
// in this order: honeypot, limit of the client, fields, proof of work, mail ceiling, send.
func (s *Server) SendContact(ctx context.Context, request apigen.SendContactRequestObject) (apigen.SendContactResponseObject, error) {
	resp, outcome, err := s.sendContact(ctx, request)
	var pe *problem.Error
	switch {
	case err == nil:
		s.stats.submissions.WithLabelValues(outcome).Inc()
	case errors.As(err, &pe):
		s.stats.submissions.WithLabelValues(pe.Code).Inc()
	}
	return resp, err
}

func (s *Server) sendContact(ctx context.Context, request apigen.SendContactRequestObject) (apigen.SendContactResponseObject, string, error) {
	body := request.Body
	if body == nil {
		return nil, "", problem.Invalid("invalid_body", nil)
	}
	if body.Website != nil && *body.Website != "" {
		return apigen.SendContact204Response{}, "honeypot", nil
	}
	if ok, wait := s.clients.Take(clientKeyOf(ctx)); !ok {
		return nil, "", problem.TooManyRequests(wait)
	}
	fields := normalize(body.Name, body.Email, body.Message)
	if bad := fields.validate(); bad != nil {
		return nil, "", problem.Invalid("invalid_fields", bad)
	}
	if body.Pow == nil {
		return nil, "", problem.Invalid("pow_required", nil)
	}
	if err := s.pow.Verify(pow.Solution{
		Algorithm: string(body.Pow.Algorithm), Challenge: body.Pow.Challenge, Number: body.Pow.Number,
		Salt: body.Pow.Salt, Signature: body.Pow.Signature,
	}); err != nil {
		return nil, "", powProblem(err)
	}
	if ok, wait := s.mails.Take(mailCeilingKey); !ok {
		s.stats.ceilingHits.Inc()
		s.warnCeiling(ctx)
		pe := problem.Unavailable("mail_limit", "the form is busy, please try again later")
		pe.RetryAfter = wait
		return nil, "", pe
	}
	// The send outlives the request: a visitor who closes the tab does not lose the mail.
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()
	if err := s.sender.Send(sendCtx, s.message(fields)); err != nil {
		s.logSendFailure(ctx, err)
		return nil, "", problem.Unavailable("send_failed", "the message could not be sent")
	}
	s.stats.mailsSent.Inc()
	return apigen.SendContact204Response{}, "ok", nil
}

func powProblem(err error) *problem.Error {
	switch {
	case errors.Is(err, pow.ErrExpired):
		return problem.Invalid("pow_expired", nil)
	case errors.Is(err, pow.ErrTooFast):
		return problem.Invalid("pow_too_fast", nil)
	case errors.Is(err, pow.ErrReplay):
		return problem.Invalid("pow_replay", nil)
	case errors.Is(err, pow.ErrBusy):
		return problem.Unavailable("pow_busy", "the form is busy, please try again later")
	default:
		return problem.Invalid("pow_invalid", nil)
	}
}

const (
	subjectPrefix    = "Kontaktanfrage von "
	subjectEllipsis  = "…"
	subjectNameRunes = 80
)

// subjectName cuts a name so that the whole subject fits in mail.MaxSubjectBytes, on a rune
// boundary, and in subjectNameRunes runes.
func subjectName(name string) string {
	if utf8.RuneCountInString(name) <= subjectNameRunes && len(subjectPrefix)+len(name) <= mail.MaxSubjectBytes {
		return name
	}
	budget := mail.MaxSubjectBytes - len(subjectPrefix) - len(subjectEllipsis)
	var out []rune
	size := 0
	for _, r := range name {
		if len(out) >= subjectNameRunes || size+utf8.RuneLen(r) > budget {
			break
		}
		out = append(out, r)
		size += utf8.RuneLen(r)
	}
	return string(out) + subjectEllipsis
}

func (s *Server) message(f contactFields) mail.Message {
	return mail.Message{
		From:    s.cfg.ContactFrom,
		To:      []string{s.cfg.ContactTo},
		ReplyTo: f.email,
		Subject: subjectPrefix + subjectName(f.name),
		Body: "Neue Kontaktanfrage über das Formular auf ostendorf.tech\n\n" +
			"Name: " + f.name + "\n" +
			"E-Mail: " + f.email + "\n\n" +
			"Nachricht:\n" + f.message + "\n",
		Headers: map[string]string{"Auto-Submitted": "auto-generated"},
	}
}

// logSendFailure logs the SMTP stage and reply code, never the error text or visitor content.
func (s *Server) logSendFailure(ctx context.Context, err error) {
	attrs := []any{"request_id", logging.RequestID(ctx)}
	var me *mail.Error
	switch {
	case errors.As(err, &me):
		attrs = append(attrs, "stage", me.Stage, "smtp_code", me.Code)
	case errors.Is(err, context.DeadlineExceeded):
		attrs = append(attrs, "stage", "timeout")
	case errors.Is(err, mail.ErrInvalid):
		attrs = append(attrs, "stage", "build")
	default:
		attrs = append(attrs, "stage", "unknown")
	}
	s.logger.ErrorContext(ctx, "contact mail not sent", attrs...)
}

// warnCeiling logs the full ceiling at most once a minute.
func (s *Server) warnCeiling(ctx context.Context) {
	s.warnMu.Lock()
	now := s.now()
	due := s.lastWarn.IsZero() || now.Sub(s.lastWarn) >= ceilingWarnEvery
	if due {
		s.lastWarn = now
	}
	s.warnMu.Unlock()
	if due {
		s.logger.WarnContext(ctx, "mail ceiling reached, contact submissions are refused", "per_hour", mailCeiling, "request_id", logging.RequestID(ctx))
	}
}
