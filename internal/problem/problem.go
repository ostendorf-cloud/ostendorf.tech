// SPDX-License-Identifier: Apache-2.0

// Package problem writes application/problem+json errors with a stable code.
package problem

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Error is one failure of a request. Err is for the log and is never sent.
type Error struct {
	Code   string
	Status int
	Title  string
	Detail string
	// Fields maps a request field to a validation code. It is sent as "fields".
	Fields map[string]string
	// RetryAfter is sent as the Retry-After header, rounded up to whole seconds, when positive.
	RetryAfter time.Duration
	Err        error
}

func (e *Error) Error() string { return e.Code + ": " + e.Title }

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Err }

// NotFound is the error of an unknown resource.
func NotFound(detail string) *Error {
	return &Error{Code: "not_found", Status: http.StatusNotFound, Title: "Not found", Detail: detail}
}

// Forbidden is the error of a refused request, such as a cross origin one.
func Forbidden(code, detail string) *Error {
	return &Error{Code: code, Status: http.StatusForbidden, Title: "Forbidden", Detail: detail}
}

// TooManyRequests is the error of a client over its limit. The client may retry after retryAfter.
func TooManyRequests(retryAfter time.Duration) *Error {
	return &Error{Code: "rate_limited", Status: http.StatusTooManyRequests, Title: "Too many requests", RetryAfter: retryAfter}
}

// Unavailable is a 503 with a stable code.
func Unavailable(code, detail string) *Error {
	return &Error{Code: code, Status: http.StatusServiceUnavailable, Title: "Service unavailable", Detail: detail}
}

// Invalid is a 400 with a stable code and, when fields is not empty, a validation code per field.
func Invalid(code string, fields map[string]string) *Error {
	return &Error{Code: code, Status: http.StatusBadRequest, Title: "Invalid request", Fields: fields}
}

type body struct {
	Code   string            `json:"code"`
	Status int               `json:"status"`
	Title  string            `json:"title"`
	Detail string            `json:"detail,omitempty"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Write sends e as application/problem+json.
func Write(w http.ResponseWriter, e *Error) {
	payload, err := json.Marshal(body{Code: e.Code, Status: e.Status, Title: e.Title, Detail: e.Detail, Fields: e.Fields})
	if err != nil {
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/problem+json")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if e.RetryAfter > 0 {
		h.Set("Retry-After", strconv.FormatInt(int64((e.RetryAfter+time.Second-1)/time.Second), 10))
	}
	w.WriteHeader(e.Status)
	_, _ = w.Write(payload)
}

// NotFoundHandler answers every request with Write(NotFound).
func NotFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { Write(w, NotFound("")) })
}
