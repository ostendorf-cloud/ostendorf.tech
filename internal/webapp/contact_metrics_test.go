package webapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/mail"
)

// failingSender is a mail.Sender that answers every Send with err.
type failingSender struct{ err error }

func (f failingSender) Send(context.Context, mail.Message) error { return f.err }

// metricsBody is the body of the admin handler's /metrics answer.
func metricsBody(t *testing.T, app *App) string {
	t.Helper()
	rec := httptest.NewRecorder()
	app.AdminHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics = %d, want 200", rec.Code)
	}
	return rec.Body.String()
}

// TestContactCountsTheMailByResult proves the contact form's sender is the
// one govue's metrics.WrapSender wraps: one submission moves exactly the
// series of its result, and the other two stay at zero.
func TestContactCountsTheMailByResult(t *testing.T) {
	tests := []struct {
		name   string
		sender mail.Sender
		want   map[string]int
	}{
		{"accepted", &fakeSender{}, map[string]int{"ok": 1, "error": 0, "refused": 0}},
		{"server error", failingSender{err: errors.New("smtp unreachable")}, map[string]int{"ok": 0, "error": 1, "refused": 0}},
		{"refused by the builder", failingSender{err: fmt.Errorf("build: %w", mail.ErrInvalid)}, map[string]int{"ok": 0, "error": 0, "refused": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := &testClock{now: time.Now()}
			app, err := New(testConfig(t, map[string]string{"CHALLENGE_KEY": validHexKey}), discardLogger(),
				WithMailSender(tt.sender), WithClock(clock.Now))
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			const addr = "198.51.100.10:1234"
			sol, _ := fetchChallenge(t, app, addr)
			clock.Advance(5 * time.Second)
			postContact(t, app, addr, submission(t, &sol), nil)

			body := metricsBody(t, app)
			for result, n := range tt.want {
				line := fmt.Sprintf(`mail_messages_total{result=%q} %d`, result, n)
				if !strings.Contains(body, line) {
					t.Errorf("metrics lack %q", line)
				}
			}
		})
	}
}

// TestContactMailMetricsStartAtZero proves the three series exist before the
// first mail, so a rate over them has a value.
func TestContactMailMetricsStartAtZero(t *testing.T) {
	app, _, _ := contactApp(t, nil)

	body := metricsBody(t, app)
	for _, result := range []string{"ok", "error", "refused"} {
		line := fmt.Sprintf(`mail_messages_total{result=%q} 0`, result)
		if !strings.Contains(body, line) {
			t.Errorf("metrics lack %q before any mail", line)
		}
	}
}

// TestContactWithoutASenderCountsNoMail proves a deployment without SMTP
// still builds: no sender, nothing to wrap, no series.
func TestContactWithoutASenderCountsNoMail(t *testing.T) {
	app, err := New(testConfig(t, map[string]string{"CHALLENGE_KEY": validHexKey}), discardLogger())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if body := metricsBody(t, app); strings.Contains(body, "mail_messages_total") {
		t.Error("metrics carry mail_messages_total without a sender")
	}
}
