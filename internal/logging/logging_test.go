// SPDX-License-Identifier: Apache-2.0

package logging_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/logging"
)

func TestLevel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		want    slog.Level
		wantErr bool
	}{
		{"", slog.LevelInfo, false},
		{"INFO", slog.LevelInfo, false},
		{"debug", slog.LevelDebug, false},
		{"warning", slog.LevelWarn, false},
		{"error", slog.LevelError, false},
		{"loud", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got, err := logging.Level(tc.in)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("Level(%q) = %v, %v", tc.in, got, err)
			}
			if err != nil && strings.Contains(err.Error(), tc.in) {
				t.Errorf("error quotes the value: %v", err)
			}
		})
	}
}

func TestNewWritesJSONAndRequestIDRoundTrips(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logging.New(&buf, slog.LevelInfo).Info("hello", "k", "v")
	if !strings.HasPrefix(buf.String(), "{") || !strings.Contains(buf.String(), `"k":"v"`) {
		t.Errorf("not a JSON line: %q", buf.String())
	}
	ctx := logging.WithRequestID(context.Background(), "abc")
	if got := logging.RequestID(ctx); got != "abc" {
		t.Errorf("RequestID = %q", got)
	}
	if got := logging.RequestID(context.Background()); got != "" {
		t.Errorf("RequestID of an empty context = %q", got)
	}
}
