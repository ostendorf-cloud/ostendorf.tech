// Package problem writes application/problem+json errors with a stable code.
package problem

import (
	"encoding/json"
	"net/http"
)

// Error is one failure of a request. Err is for the log and is never sent.
type Error struct {
	Code   string
	Status int
	Title  string
	Detail string
	Err    error
}

func (e *Error) Error() string { return e.Code + ": " + e.Title }

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Err }

// NotFound is the error of an unknown resource.
func NotFound(detail string) *Error {
	return &Error{Code: "not_found", Status: http.StatusNotFound, Title: "Not found", Detail: detail}
}

type body struct {
	Code   string `json:"code"`
	Status int    `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

// Write sends e as application/problem+json.
func Write(w http.ResponseWriter, e *Error) {
	payload, err := json.Marshal(body{Code: e.Code, Status: e.Status, Title: e.Title, Detail: e.Detail})
	if err != nil {
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/problem+json")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(e.Status)
	_, _ = w.Write(payload)
}

// NotFoundHandler answers every request with Write(NotFound).
func NotFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { Write(w, NotFound("")) })
}
