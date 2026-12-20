package problem_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/problem"
)

func TestWriteSendsProblemJSONWithoutTheCause(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	problem.Write(rec, &problem.Error{Code: "boom", Status: http.StatusTeapot, Title: "Boom", Err: errors.New("internal detail")})
	if rec.Code != http.StatusTeapot || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("code %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["code"] != "boom" || got["title"] != "Boom" || got["status"] != float64(http.StatusTeapot) {
		t.Errorf("body = %v", got)
	}
	if strings.Contains(rec.Body.String(), "internal detail") {
		t.Errorf("the cause leaked: %s", rec.Body.String())
	}
}

func TestNotFoundHandler(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	problem.NotFoundHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("code = %d", rec.Code)
	}
}
