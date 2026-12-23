// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/api"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/apiconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/feedclient"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/pow"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []mail.Message
	err  error
}

func (f *fakeSender) Send(_ context.Context, m mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeSender) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type env struct {
	srv    http.Handler
	sender *fakeSender
	clock  *clock
	logs   *bytes.Buffer
	cache  *feedclient.Cache
}

type option func(*apiconfig.Config)

func noSMTP(c *apiconfig.Config) { c.SMTP = nil }

func newEnv(t *testing.T, opts ...option) *env {
	t.Helper()
	site, _ := url.Parse("http://localhost:3000")
	cfg := apiconfig.Config{
		ListenAddr: ":0", AdminListenAddr: ":1", SiteURL: site,
		SMTP:      &mail.Config{Host: "mail.test", Port: 587, HeloName: "localhost"},
		ContactTo: "<inbox@example.org>", ContactFrom: `"ostendorf.tech" <no-reply@ostendorf.cloud>`,
		ContactBurst: 5, ContactPer: 10 * time.Minute,
		Operator: apiconfig.Operator{Name: "Muster GmbH", City: "Musterstadt", Email: "kontakt@example.org", Phone: "+49 1"},
	}
	for _, o := range opts {
		o(&cfg)
	}
	e := &env{sender: &fakeSender{}, clock: &clock{t: time.Unix(1_800_000_000, 0)}, logs: &bytes.Buffer{}, cache: &feedclient.Cache{}}
	s, err := api.New(cfg, api.Deps{
		Logger: slog.New(slog.NewJSONHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		Cache:  e.cache, Sender: e.sender, Now: e.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.srv = s.Handler()
	return e
}

func (e *env) do(t *testing.T, method, path string, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rd)
	req.RemoteAddr = "203.0.113.7:5555"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

type problemBody struct {
	Code   string            `json:"code"`
	Status int               `json:"status"`
	Fields map[string]string `json:"fields"`
}

func readProblem(t *testing.T, rec *httptest.ResponseRecorder) problemBody {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("content type %q, body %s", ct, rec.Body.String())
	}
	var p problemBody
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Status != rec.Code {
		t.Errorf("body status %d, response %d", p.Status, rec.Code)
	}
	return p
}

func (e *env) putPosts() {
	e.cache.Set([]*feedclient.CachedPost{
		{ID: "1", Alt: "one", Permalink: "https://www.instagram.com/p/1/", Image: []byte("\x89PNG-one"), ContentType: "image/png", ETag: `"abc"`},
		{ID: "2", Alt: "two", Permalink: "https://www.instagram.com/p/2/", Image: []byte("jpg-two"), ContentType: "image/jpeg", ETag: `"def"`},
	})
}

func TestInstagramList(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	rec := e.do(t, http.MethodGet, "/v1/instagram", "", nil)
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"posts":[]}` || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("empty: %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
	}
	e.putPosts()
	rec = e.do(t, http.MethodGet, "/v1/instagram", "", nil)
	var got struct{ Posts []map[string]string }
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || len(got.Posts) != 2 || got.Posts[0]["id"] != "1" || got.Posts[0]["alt"] != "one" || got.Posts[0]["permalink"] == "" {
		t.Errorf("list: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "public, max-age=604800" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", rec.Header())
	}
	if strings.Contains(rec.Body.String(), "PNG") {
		t.Error("the list carries picture bytes")
	}
}

func TestInstagramImage(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.putPosts()
	rec := e.do(t, http.MethodGet, "/v1/instagram/2", "", nil)
	if rec.Code != 200 || rec.Body.String() != "jpg-two" || rec.Header().Get("Content-Type") != "image/jpeg" ||
		rec.Header().Get("ETag") != `"def"` || rec.Header().Get("Cache-Control") != "public, max-age=604800" {
		t.Errorf("image: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	rec = e.do(t, http.MethodGet, "/v1/instagram/2", "", map[string]string{"If-None-Match": `"def"`})
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Errorf("conditional: %d %q", rec.Code, rec.Body.String())
	}
	rec = e.do(t, http.MethodGet, "/v1/instagram/2", "", map[string]string{"If-None-Match": `"other"`})
	if rec.Code != 200 {
		t.Errorf("other etag: %d", rec.Code)
	}
	rec = e.do(t, http.MethodGet, "/v1/instagram/unknown", "", nil)
	if rec.Code != 404 || readProblem(t, rec).Code != "not_found" {
		t.Errorf("unknown: %d %s", rec.Code, rec.Body.String())
	}
}

func TestOperator(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		opt   option
		phone bool
	}{
		{"with phone", func(*apiconfig.Config) {}, true},
		{"without phone", func(c *apiconfig.Config) { c.Operator.Phone = "" }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := newEnv(t, tt.opt).do(t, http.MethodGet, "/v1/operator", "", nil)
			var got map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			_, hasPhone := got["phone"]
			if rec.Code != 200 || got["name"] != "Muster GmbH" || got["city"] != "Musterstadt" || got["email"] != "kontakt@example.org" || hasPhone != tt.phone {
				t.Errorf("%d %v", rec.Code, got)
			}
		})
	}
}

func TestUnknownRouteIsAProblem(t *testing.T) {
	t.Parallel()
	rec := newEnv(t).do(t, http.MethodGet, "/nope", "", nil)
	if rec.Code != 404 || readProblem(t, rec).Code != "not_found" {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

type challenge struct {
	Algorithm string `json:"algorithm"`
	Challenge string `json:"challenge"`
	Maxnumber int64  `json:"maxnumber"`
	Salt      string `json:"salt"`
	Signature string `json:"signature"`
}

// solvedPow fetches a challenge, waits out the minimum age and solves it like the browser does.
func (e *env) solvedPow(t *testing.T) map[string]any {
	t.Helper()
	rec := e.do(t, http.MethodGet, "/v1/contact/challenge", "", map[string]string{"X-Forwarded-For": ""})
	if rec.Code != 200 {
		t.Fatalf("challenge: %d %s", rec.Code, rec.Body.String())
	}
	var c challenge
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	e.clock.advance(5 * time.Second)
	for n := int64(0); n <= c.Maxnumber; n++ {
		if pow.Hash(c.Salt, n) == c.Challenge {
			return map[string]any{"algorithm": c.Algorithm, "challenge": c.Challenge, "number": n, "salt": c.Salt, "signature": c.Signature}
		}
	}
	t.Fatal("unsolvable challenge")
	return nil
}

func validBody(p map[string]any) map[string]any {
	b := map[string]any{"name": "Erika Mustermann", "email": "erika@example.com", "message": "Hallo\nWelt"}
	if p != nil {
		b["pow"] = p
	}
	return b
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var jsonHeaders = map[string]string{"Content-Type": "application/json"}

func TestChallenge(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	rec := e.do(t, http.MethodGet, "/v1/contact/challenge", "", nil)
	var c challenge
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || c.Algorithm != "SHA-256" || c.Maxnumber != 300000 || !strings.HasSuffix(c.Salt, "&") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("%d %+v %v", rec.Code, c, rec.Header())
	}

	off := newEnv(t, noSMTP)
	rec = off.do(t, http.MethodGet, "/v1/contact/challenge", "", nil)
	if rec.Code != 503 || readProblem(t, rec).Code != "not_configured" {
		t.Errorf("without smtp: %d %s", rec.Code, rec.Body.String())
	}
}

func TestChallengeRateLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for i := range 10 {
		if rec := e.do(t, http.MethodGet, "/v1/contact/challenge", "", nil); rec.Code != 200 {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
	rec := e.do(t, http.MethodGet, "/v1/contact/challenge", "", nil)
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" || readProblem(t, rec).Code != "rate_limited" {
		t.Errorf("%d %v", rec.Code, rec.Header())
	}
	e.clock.advance(20 * time.Second)
	if rec := e.do(t, http.MethodGet, "/v1/contact/challenge", "", nil); rec.Code != 200 {
		t.Errorf("after the window: %d", rec.Code)
	}
}

func TestContactSuccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	body := jsonOf(t, validBody(e.solvedPow(t)))
	rec := e.do(t, http.MethodPost, "/v1/contact", body, map[string]string{"Content-Type": "application/json; charset=utf-8", "Origin": "http://localhost:3000"})
	if rec.Code != 204 || rec.Body.Len() != 0 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	if e.sender.count() != 1 {
		t.Fatalf("sent %d", e.sender.count())
	}
	m := e.sender.sent[0]
	if m.From != `"ostendorf.tech" <no-reply@ostendorf.cloud>` || m.To[0] != "<inbox@example.org>" || m.ReplyTo != "erika@example.com" ||
		m.Subject != "Kontaktanfrage von Erika Mustermann" || m.Headers["Auto-Submitted"] != "auto-generated" ||
		!strings.Contains(m.Body, "Name: Erika Mustermann") || !strings.Contains(m.Body, "E-Mail: erika@example.com") || !strings.Contains(m.Body, "Hallo\nWelt") {
		t.Errorf("message %+v", m)
	}
	if _, err := mail.Build(m); err != nil {
		t.Errorf("the message does not build: %v", err)
	}
}

func TestContactChecksInOrder(t *testing.T) {
	t.Parallel()
	good := func(e *env, t *testing.T) string { return jsonOf(t, validBody(e.solvedPow(t))) }
	tests := []struct {
		name    string
		opts    []option
		headers map[string]string
		body    func(e *env, t *testing.T) string
		status  int
		code    string
		fields  map[string]string
	}{
		{"wrong origin", nil, map[string]string{"Origin": "https://evil.example", "Content-Type": "application/json"}, good, 403, "cross_origin", nil},
		{"sec-fetch-site cross-site", nil, map[string]string{"Sec-Fetch-Site": "cross-site", "Content-Type": "application/json"}, good, 403, "cross_origin", nil},
		{"not configured", []option{noSMTP}, jsonHeaders, func(_ *env, t *testing.T) string { return jsonOf(t, validBody(nil)) }, 503, "not_configured", nil},
		{"wrong content type", nil, map[string]string{"Content-Type": "text/plain"}, good, 415, "unsupported_media_type", nil},
		{"no content type", nil, nil, good, 415, "unsupported_media_type", nil},
		{"body too big", nil, jsonHeaders, func(*env, *testing.T) string {
			return `{"name":"a","email":"a@example.com","message":"` + strings.Repeat("x", 70<<10) + `"}`
		}, 413, "body_too_large", nil},
		{"not json", nil, jsonHeaders, func(*env, *testing.T) string { return `nope` }, 400, "invalid_body", nil},
		{"unknown field", nil, jsonHeaders, func(*env, *testing.T) string {
			return `{"name":"a","email":"a@example.com","message":"m","admin":true}`
		}, 400, "invalid_body", nil},
		{"trailing data", nil, jsonHeaders, func(*env, *testing.T) string {
			return `{"name":"a","email":"a@example.com","message":"m"} {}`
		}, 400, "invalid_body", nil},
		{"wrong type", nil, jsonHeaders, func(*env, *testing.T) string {
			return `{"name":5,"email":"a@example.com","message":"m"}`
		}, 400, "invalid_body", nil},
		{
			"all fields missing", nil, jsonHeaders, func(*env, *testing.T) string { return `{}` }, 400, "invalid_fields",
			map[string]string{"name": "required", "email": "required", "message": "required"},
		},
		{"blank name", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["name"] = " \u200b "
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"name": "required"}},
		{"name too long", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["name"] = strings.Repeat("ä", 201)
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"name": "too_long"}},
		{"name with line break", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["name"] = "A\r\nBcc: x@example.com"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"name": "invalid_chars"}},
		{"email with line break", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["email"] = "a@example.com\nBcc: x@example.com"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"email": "invalid_chars"}},
		{"email non ascii", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["email"] = "jörg@example.com"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"email": "non_ascii_email"}},
		{"email invalid", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["email"] = "Erika <erika@example.com>"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"email": "invalid"}},
		{"email too long", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["email"] = strings.Repeat("a", 250) + "@e.co"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"email": "too_long"}},
		{"message too long", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["message"] = strings.Repeat("m", 5001)
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"message": "too_long"}},
		{"message with control character", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["message"] = "a\x00b"
			return jsonOf(t, b)
		}, 400, "invalid_fields", map[string]string{"message": "invalid_chars"}},
		{"pow missing", nil, jsonHeaders, func(_ *env, t *testing.T) string { return jsonOf(t, validBody(nil)) }, 400, "pow_required", nil},
		{"pow wrong", nil, jsonHeaders, func(e *env, t *testing.T) string {
			p := e.solvedPow(t)
			p["number"] = p["number"].(int64) + 1
			return jsonOf(t, validBody(p))
		}, 400, "pow_invalid", nil},
		{"pow malformed", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			return jsonOf(t, validBody(map[string]any{"algorithm": "SHA-256", "challenge": "x", "number": 1, "salt": "s", "signature": "x"}))
		}, 400, "pow_invalid", nil},
		{"pow expired", nil, jsonHeaders, func(e *env, t *testing.T) string {
			p := e.solvedPow(t)
			e.clock.advance(11 * time.Minute)
			return jsonOf(t, validBody(p))
		}, 400, "pow_expired", nil},
		{"pow too fast", nil, jsonHeaders, func(e *env, t *testing.T) string {
			p := e.solvedPow(t)
			e.clock.advance(-4 * time.Second)
			return jsonOf(t, validBody(p))
		}, 400, "pow_too_fast", nil},
		{"honeypot filled", nil, jsonHeaders, func(_ *env, t *testing.T) string {
			b := validBody(nil)
			b["website"] = "http://spam.example"
			return jsonOf(t, b)
		}, 204, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t, tt.opts...)
			body := tt.body(e, t)
			rec := e.do(t, http.MethodPost, "/v1/contact", body, tt.headers)
			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status != 204 {
				p := readProblem(t, rec)
				if p.Code != tt.code {
					t.Errorf("code %q, want %q", p.Code, tt.code)
				}
				if tt.fields != nil && !equalMaps(p.Fields, tt.fields) {
					t.Errorf("fields %v, want %v", p.Fields, tt.fields)
				}
			}
			if e.sender.count() != 0 {
				t.Errorf("a refused submission sent %d mails", e.sender.count())
			}
		})
	}
}

func equalMaps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestContactReplayIsRefused(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	body := jsonOf(t, validBody(e.solvedPow(t)))
	if rec := e.do(t, http.MethodPost, "/v1/contact", body, jsonHeaders); rec.Code != 204 {
		t.Fatalf("first: %d %s", rec.Code, rec.Body.String())
	}
	rec := e.do(t, http.MethodPost, "/v1/contact", body, jsonHeaders)
	if rec.Code != 400 || readProblem(t, rec).Code != "pow_replay" || e.sender.count() != 1 {
		t.Errorf("second: %d %s, sent %d", rec.Code, rec.Body.String(), e.sender.count())
	}
}

func TestContactRateLimitPerClient(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *apiconfig.Config) { c.ContactBurst = 2; c.ContactPer = time.Minute })
	post := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/contact", strings.NewReader(`{"name":"","email":"","message":""}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		e.srv.ServeHTTP(rec, req)
		return rec
	}
	for i := range 2 {
		if rec := post("203.0.113.7:1"); rec.Code != 400 {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
	rec := post("203.0.113.7:2")
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "30" || readProblem(t, rec).Code != "rate_limited" {
		t.Errorf("%d %v %s", rec.Code, rec.Header(), rec.Body.String())
	}
	if rec := post("203.0.113.8:1"); rec.Code != 400 {
		t.Errorf("another client: %d", rec.Code)
	}
	e.clock.advance(31 * time.Second)
	if rec := post("203.0.113.7:3"); rec.Code != 400 {
		t.Errorf("after the wait: %d", rec.Code)
	}
}

func TestContactForgedForwardedForDoesNotEscapeTheLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *apiconfig.Config) { c.ContactBurst = 1 })
	for i, want := range []int{400, 429} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/contact", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", "198.51.100."+string(rune('1'+i)))
		req.RemoteAddr = "203.0.113.7:1"
		rec := httptest.NewRecorder()
		e.srv.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("request %d: %d, want %d", i, rec.Code, want)
		}
	}
}

func TestContactMailCeiling(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *apiconfig.Config) { c.ContactBurst = 100_000 })
	send := func() *httptest.ResponseRecorder {
		return e.do(t, http.MethodPost, "/v1/contact", jsonOf(t, validBody(e.solvedPow(t))), jsonHeaders)
	}
	// Solving a challenge moves the clock by five seconds, so the ceiling refills a little
	// (50 per hour) while the test runs. Send until the first refusal.
	var rec *httptest.ResponseRecorder
	for range 60 {
		if rec = send(); rec.Code != 204 {
			break
		}
	}
	p := readProblem(t, rec)
	if rec.Code != 503 || p.Code != "mail_limit" || rec.Header().Get("Retry-After") == "" || e.sender.count() < 50 || e.sender.count() > 55 {
		t.Errorf("%d %+v %v sent %d", rec.Code, p, rec.Header(), e.sender.count())
	}
	if !strings.Contains(e.logs.String(), "mail ceiling reached") {
		t.Error("the ceiling was not logged")
	}
}

func TestContactSendFailureHidesVisitorText(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.sender.err = &mail.Error{Stage: "rcpt", Code: 550, Err: errors.New("550 mailbox erika@example.com secret-visitor-text")}
	b := validBody(e.solvedPow(t))
	b["message"] = "secret-visitor-text"
	rec := e.do(t, http.MethodPost, "/v1/contact", jsonOf(t, b), jsonHeaders)
	if rec.Code != 503 || readProblem(t, rec).Code != "send_failed" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	logs := e.logs.String()
	if !strings.Contains(logs, `"stage":"rcpt"`) || !strings.Contains(logs, `"smtp_code":550`) {
		t.Errorf("stage and code missing from the log: %s", logs)
	}
	for _, leak := range []string{"secret-visitor-text", "erika@example.com", "Erika Mustermann"} {
		if strings.Contains(logs, leak) || strings.Contains(rec.Body.String(), leak) {
			t.Errorf("%q leaked", leak)
		}
	}
}

func TestHoneypotSendsNothingAndHidesIt(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	b := validBody(nil)
	b["website"] = "x"
	rec := e.do(t, http.MethodPost, "/v1/contact", jsonOf(t, b), jsonHeaders)
	if rec.Code != 204 || e.sender.count() != 0 {
		t.Errorf("%d, sent %d", rec.Code, e.sender.count())
	}
}

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for _, path := range []string{"/v1/operator", "/v1/instagram", "/nope", "/v1/contact/challenge"} {
		if rec := e.do(t, http.MethodGet, path, "", nil); rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: headers %v", path, rec.Header())
		}
	}
}

func TestContactMailBuildsForLongMultiByteNames(t *testing.T) {
	t.Parallel()
	names := map[string]string{
		"cjk":       strings.Repeat("中", 200),
		"emoji":     strings.Repeat("😀", 200),
		"ascii":     strings.Repeat("n", 200),
		"mixed":     strings.Repeat("aä中😀", 50),
		"short cjk": strings.Repeat("中", 79),
	}
	for name, value := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			b := validBody(e.solvedPow(t))
			b["name"] = value
			rec := e.do(t, http.MethodPost, "/v1/contact", jsonOf(t, b), jsonHeaders)
			if rec.Code != 204 || e.sender.count() != 1 {
				t.Fatalf("%d %s", rec.Code, rec.Body.String())
			}
			m := e.sender.sent[0]
			if _, err := mail.Build(m); err != nil {
				t.Errorf("the sent message does not build: %v", err)
			}
			if !strings.Contains(m.Body, "Name: "+value) {
				t.Error("the body lost the full name")
			}
		})
	}
}
