// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// scrape returns the body of the app's /metrics answer.
func scrape(t *testing.T, a *App) string {
	t.Helper()
	rec := serve(t, a.AdminHandler(), http.MethodGet, "/metrics")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics = %d, want 200", rec.Code)
	}
	return rec.Body.String()
}

func TestNewSyncMetrics_StartsEverySeriesAtZero(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{token: "tok-1"}, time.Hour)
	body := scrape(t, a)
	for _, want := range []string{
		`ostendorf_tech_feed_syncs_total{result="ok"} 0`,
		`ostendorf_tech_feed_syncs_total{result="error"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics lack %q before any cycle", want)
		}
	}
}

func TestApp_Run_CountsFinishedCycles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		meta   *fakeMeta
		tokens *fakeTokenSource
		want   []string
	}{
		{
			name:   "cycle that finds posts",
			meta:   &fakeMeta{},
			tokens: &fakeTokenSource{token: "tok-1"},
			want:   []string{`ostendorf_tech_feed_syncs_total{result="ok"} 1`, `ostendorf_tech_feed_syncs_total{result="error"} 0`},
		},
		{
			name:   "cycle that finds zero posts",
			meta:   &fakeMeta{empty: true},
			tokens: &fakeTokenSource{token: "tok-1"},
			want:   []string{`ostendorf_tech_feed_syncs_total{result="ok"} 1`, `ostendorf_tech_feed_syncs_total{result="error"} 0`},
		},
		{
			name:   "cycle without a usable token",
			meta:   &fakeMeta{},
			tokens: &fakeTokenSource{err: errors.New("openbao unreachable")},
			want:   []string{`ostendorf_tech_feed_syncs_total{result="ok"} 0`, `ostendorf_tech_feed_syncs_total{result="error"} 1`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := newTestAppWithSyncer(tt.meta, tt.tokens, time.Hour)
			ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancel()
			a.run(ctx)

			body := scrape(t, a)
			for _, want := range tt.want {
				if !strings.Contains(body, want) {
					t.Errorf("metrics lack %q", want)
				}
			}
		})
	}
}

// A cycle that the shutdown cut short did not finish, so it counts as
// neither result.
func TestApp_Run_DoesNotCountACycleCutByShutdown(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{err: context.Canceled}, time.Hour)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	a.run(ctx)

	body := scrape(t, a)
	for _, want := range []string{
		`ostendorf_tech_feed_syncs_total{result="ok"} 0`,
		`ostendorf_tech_feed_syncs_total{result="error"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics lack %q after a canceled cycle", want)
		}
	}
}
