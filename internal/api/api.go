// SPDX-License-Identifier: Apache-2.0

// Package api implements the HTTP API of ostendorf.tech: the Instagram posts of the feed
// service, the contact form and the facts of the operator. It implements the strict server
// interface that internal/apigen generates from api/openapi.yaml.
//
// Everything the contact form remembers lives in this process: the rate limits, the mail
// ceiling and the record of used proofs of work. It must run as one replica.
package api

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/apiconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/apigen"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/clientip"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/feedclient"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/health"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/httpserver"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/mail"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/metrics"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/pow"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/ratelimit"
)

// Fixed limits. Only the limit of the contact form per client is configurable.
const (
	maxBodyBytes     = 64 << 10
	sendTimeout      = 10 * time.Second
	maxLimiterKeys   = 100_000
	challengeBurst   = 10
	challengePer     = 20 * time.Second
	mailCeiling      = 50
	mailCeilingPer   = time.Hour
	mailCeilingKey   = "mail"
	ceilingWarnEvery = time.Minute
)

// Route patterns the middleware acts on.
const (
	patternContact   = "POST /v1/contact"
	patternChallenge = "GET /v1/contact/challenge"
)

// Deps are what a Server needs besides its configuration.
type Deps struct {
	Logger *slog.Logger
	// Cache holds the posts. It may be empty.
	Cache *feedclient.Cache
	// Sender sends the contact mails. Nil means: build an SMTP sender from the configuration.
	Sender mail.Sender
	// Now is the clock. Nil means the wall clock.
	Now func() time.Time
}

// Server is the API.
type Server struct {
	cfg    apiconfig.Config
	logger *slog.Logger
	cache  *feedclient.Cache
	sender mail.Sender
	now    func() time.Time

	pow       *pow.Service
	origin    *http.CrossOriginProtection
	resolver  *clientip.Resolver
	clients   *ratelimit.Limiter
	challenge *ratelimit.Limiter
	mails     *ratelimit.Limiter

	health  *health.Registry
	metrics *metrics.Registry
	stats   *stats

	warnMu   sync.Mutex
	lastWarn time.Time
}

var _ apigen.StrictServerInterface = (*Server)(nil)

// New builds the server.
func New(cfg apiconfig.Config, deps Deps) (*Server, error) {
	s := &Server{
		cfg: cfg, logger: deps.Logger, cache: deps.Cache, sender: deps.Sender, now: deps.Now,
		resolver: clientip.NewResolver(cfg.TrustedProxies),
		health:   health.New(deps.Logger),
		metrics:  metrics.New(),
	}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}
	if s.cache == nil {
		s.cache = &feedclient.Cache{}
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.stats = newStats(s.metrics)
	s.clients = ratelimit.New(cfg.ContactBurst, cfg.ContactPer, maxLimiterKeys, s.now)
	s.challenge = ratelimit.New(challengeBurst, challengePer, maxLimiterKeys, s.now)
	s.mails = ratelimit.New(mailCeiling, mailCeilingPer, 1, s.now)

	s.origin = http.NewCrossOriginProtection()
	if err := s.origin.AddTrustedOrigin(origin(cfg.SiteURL)); err != nil {
		return nil, fmt.Errorf("api: trusted origin: %w", err)
	}

	if cfg.SMTP != nil {
		// A key drawn at start: a restart invalidates challenges in flight, which one replica accepts.
		key := make([]byte, pow.MinKeyLen)
		if _, err := rand.Read(key); err != nil {
			return nil, fmt.Errorf("api: challenge key: %w", err)
		}
		var err error
		s.pow, err = pow.New(pow.Config{Audience: cfg.SiteURL.Hostname(), Key: key, Now: s.now})
		if err != nil {
			return nil, fmt.Errorf("api: %w", err)
		}
		if s.sender == nil {
			if s.sender, err = mail.NewSMTP(*cfg.SMTP); err != nil {
				return nil, fmt.Errorf("api: %w", err)
			}
		}
		if cfg.SMTP.Security == mail.Plain {
			s.logger.Warn("SMTP_PLAIN is set: mail goes out without TLS, use it only with a local mail catcher")
		}
	} else {
		s.logger.Warn("SMTP_HOST is not set: the contact form answers 503")
	}
	return s, nil
}

// configured reports whether the contact form can send.
func (s *Server) configured() bool { return s.pow != nil && s.sender != nil }

// Handler is the public handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	strict := apigen.NewStrictHandlerWithOptions(s, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  s.requestError,
		ResponseErrorHandlerFunc: s.responseError,
	})
	apigen.HandlerWithOptions(strict, apigen.StdHTTPServerOptions{
		BaseRouter:       mux,
		Middlewares:      []apigen.MiddlewareFunc{s.routeMiddleware},
		ErrorHandlerFunc: s.requestError,
	})
	mux.Handle("/", problem.NotFoundHandler())
	var handler http.Handler = mux
	if s.cfg.APIURL != nil {
		handler = allowOrigin(origin(s.cfg.SiteURL), handler)
	}
	return httpserver.Chain(securityHeaders(handler),
		httpserver.RequestID(), httpserver.Recover(s.logger), httpserver.AccessLog(s.logger, s.metrics.Observe))
}

// AdminHandler serves health and metrics on the second listener.
func (s *Server) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	s.health.Handle(mux)
	mux.Handle("GET /metrics", s.metrics.Handler())
	return httpserver.Chain(mux, httpserver.RequestID(), httpserver.Recover(s.logger))
}

// Drain makes readiness fail, before the listeners stop.
func (s *Server) Drain() { s.health.Drain() }

// securityHeaders sets the headers of every answer.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		next.ServeHTTP(w, r)
	})
}

type ctxKey int

const (
	requestKey ctxKey = iota
	clientKey
)

// routeMiddleware runs after the route is matched. It keeps the request for ServeContent and
// the client key for the limits, and runs the checks of the contact form that come before the
// strict handler decodes the body.
func (s *Server) routeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), requestKey, r)
		ctx = context.WithValue(ctx, clientKey, clientip.Key(s.resolver.Resolve(r)))
		r = r.WithContext(ctx)
		switch r.Pattern {
		case patternContact:
			w.Header().Set("Cache-Control", "no-store")
			if err := s.preflight(r); err != nil {
				s.refuse(w, r, err)
				return
			}
		case patternChallenge:
			w.Header().Set("Cache-Control", "no-store")
			if ok, wait := s.challenge.Take(clientKeyOf(ctx)); !ok {
				s.refuse(w, r, problem.TooManyRequests(wait))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func clientKeyOf(ctx context.Context) string {
	k, _ := ctx.Value(clientKey).(string)
	return k
}

func requestOf(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey).(*http.Request)
	return r
}

// requestError answers a request the generated code cannot read.
func (s *Server) requestError(w http.ResponseWriter, r *http.Request, _ error) {
	s.refuse(w, r, problem.Invalid("invalid_body", nil))
}

// responseError answers an error a handler returned.
func (s *Server) responseError(w http.ResponseWriter, r *http.Request, err error) {
	var pe *problem.Error
	if !errors.As(err, &pe) {
		s.logger.ErrorContext(r.Context(), "request failed", "request_id", logging.RequestID(r.Context()), "error", err.Error())
		pe = &problem.Error{Code: "internal", Status: http.StatusInternalServerError, Title: "Internal error"}
	}
	problem.Write(w, pe)
}

// refuse answers a refused request and counts it when it is a contact submission.
func (s *Server) refuse(w http.ResponseWriter, r *http.Request, err error) {
	var pe *problem.Error
	if errors.As(err, &pe) && r.Pattern == patternContact {
		s.stats.submissions.WithLabelValues(pe.Code).Inc()
	}
	s.responseError(w, r, err)
}
