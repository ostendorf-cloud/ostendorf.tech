// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/health"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/instagram"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/openbao"
)

// hostTransport serves every host in process from one handler, so no test
// here ever opens a socket, matching internal/instagram/instagram_test.go's
// own approach.
type hostTransport struct{ h http.Handler }

func (t hostTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	return rec.Result(), nil
}

// jpegBytes are minimal valid JPEG headers, enough for http.DetectContentType.
var jpegBytes = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)

// fakeMeta is a minimal in-process fake of the Graph API's me/media
// endpoint plus its CDN, just enough for Syncer.Sync to succeed. empty
// makes me/media answer with zero posts, the way a genuinely empty
// Instagram account would.
type fakeMeta struct {
	mediaCalls int
	empty      bool
}

func (f *fakeMeta) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Host == "graph.test" && strings.HasSuffix(r.URL.Path, "/me/media"):
		f.mediaCalls++
		media := []instagram.Media{
			{ID: "1", MediaType: "IMAGE", MediaURL: "https://cdn.test/a.jpg", Permalink: "https://www.instagram.com/p/A/"},
		}
		if f.empty {
			media = nil
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": media})
	case r.Host == "cdn.test" && r.URL.Path == "/a.jpg":
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(jpegBytes)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// fakeTokenSource is a hand-written instagram.TokenSource: it returns
// token or err, and counts how often it was asked.
// failFirst makes the first N calls fail before the token is returned.
type fakeTokenSource struct {
	mu        sync.Mutex
	token     string
	err       error
	failFirst int
	calls     int
}

func (f *fakeTokenSource) Token(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls <= f.failFirst {
		return "", errors.New("openbao refused the connection")
	}
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

// newTestAppWithSyncer builds an App whose syncer talks to an in-process
// fake Meta through a fake TokenSource, with no OpenBao or real network
// involved anywhere.
func newTestAppWithSyncer(meta *fakeMeta, tokens *fakeTokenSource, interval time.Duration) *App {
	client := instagram.NewClient("v23.0")
	client.BaseURL = "https://graph.test"
	client.HTTP = &http.Client{Transport: hostTransport{meta}}
	client.MaxImageBytes = 1000
	client.AllowedImageHosts = []string{"cdn.test"}

	f := &instagram.Feed{}
	syncer := &instagram.Syncer{
		Client: client,
		Tokens: tokens,
		Count:  20,
		Feed:   f,
		Logger: discardLogger(),
	}

	a := &App{
		logger: discardLogger(), feed: f, syncer: syncer, interval: interval, health: health.New(nil),
		retryFirst: time.Millisecond, retryCap: 5 * time.Millisecond,
	}
	a.metrics, a.requests = newMetrics()
	a.metricsHandler = a.requests.Handler()
	a.health.Add("feed", readinessCheckTimeout, a.checkReady)
	a.handler = a.buildHandler()
	return a
}

// TestRunFlipsReadyOnSuccessfulCycle exercises run itself, not Sync
// directly: a context that outlives one cycle but not the long interval
// that follows it proves run flips ready to true before it goes back to
// sleep.
func TestRunFlipsReadyOnSuccessfulCycle(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{token: "tok-1"}, time.Hour)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	a.run(ctx)

	if !a.ready.Load() {
		t.Error("ready = false after a successful cycle, want true")
	}
	if len(a.feed.Posts()) != 1 {
		t.Errorf("posts = %d, want 1", len(a.feed.Posts()))
	}
}

// TestRunFlipsReadyOnSuccessfulCycleWithZeroPosts proves a genuinely empty
// Instagram account reaches readiness like any other account: AGENTS.md,
// charts/ostendorf.tech/README.md and the smoke test's own header all say
// readiness needs a usable token and one completed sync cycle against
// Meta, not a non-empty feed, and this is the case that would catch a
// regression back to requiring posts.
func TestRunFlipsReadyOnSuccessfulCycleWithZeroPosts(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{empty: true}, &fakeTokenSource{token: "tok-1"}, time.Hour)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	a.run(ctx)

	if !a.ready.Load() {
		t.Error("ready = false after a cycle that reached Meta and found zero posts, want true")
	}
	if len(a.feed.Posts()) != 0 {
		t.Errorf("posts = %d, want 0", len(a.feed.Posts()))
	}
}

func TestRunKeepsReadyFalseOnTokenSourceError(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{err: errors.New("openbao unreachable")}, time.Millisecond)

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	a.run(ctx)

	if a.ready.Load() {
		t.Error("ready = true after every cycle failed, want false")
	}
	if len(a.feed.Posts()) != 0 {
		t.Errorf("posts = %d, want 0: nothing ever synced", len(a.feed.Posts()))
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	t.Parallel()

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{err: errors.New("unreachable")}, time.Hour)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		a.run(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("run did not return after its context was canceled")
	}
}

// TestRunStaysReadyAfterALaterFailure proves readiness is sticky: once a
// cycle has succeeded, a later failed cycle must not flip it back to
// false, the same "last good feed stays" principle Syncer.Sync already
// applies to the feed contents themselves.
func TestRunStaysReadyAfterALaterFailure(t *testing.T) {
	t.Parallel()

	meta := &fakeMeta{}
	tokens := &fakeTokenSource{token: "tok-1"}
	a := newTestAppWithSyncer(meta, tokens, time.Hour)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	a.run(ctx)
	cancel()
	if !a.ready.Load() {
		t.Fatal("ready = false after the first cycle, want true")
	}

	// From here, every further call to the TokenSource fails, mirroring
	// what the loop would see on a later cycle.
	tokens.err = fmt.Errorf("openbao unreachable")
	ctx, cancel = context.WithTimeout(t.Context(), 100*time.Millisecond)
	a.run(ctx)
	cancel()

	if !a.ready.Load() {
		t.Error("ready = false after a later failure, want it to stay true")
	}
	if len(a.feed.Posts()) != 1 {
		t.Errorf("posts = %d, want the feed from the first cycle to still be there", len(a.feed.Posts()))
	}
}

// TestRunRetriesTheFirstSyncUntilItSucceeds proves the start backoff: with
// an interval of one hour, the retries after the failed first tries must
// not wait for the interval.
func TestRunRetriesTheFirstSyncUntilItSucceeds(t *testing.T) {
	t.Parallel()

	meta := &fakeMeta{}
	tokens := &fakeTokenSource{token: "tok-1", failFirst: 3}
	a := newTestAppWithSyncer(meta, tokens, time.Hour)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	a.run(ctx)

	if !a.ready.Load() {
		t.Error("ready = false, want true after the fourth try")
	}
	if tokens.calls != 4 {
		t.Errorf("token calls = %d, want 4: three failures, then one success", tokens.calls)
	}
	if len(a.feed.Posts()) != 1 {
		t.Errorf("posts = %d, want 1", len(a.feed.Posts()))
	}
}

func TestNextBackoff(t *testing.T) {
	t.Parallel()

	tests := []struct{ from, want time.Duration }{
		{time.Second, 2 * time.Second},
		{2 * time.Second, 4 * time.Second},
		{4 * time.Second, 8 * time.Second},
		{8 * time.Second, 16 * time.Second},
		{16 * time.Second, 30 * time.Second},
		{30 * time.Second, 30 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.from.String(), func(t *testing.T) {
			t.Parallel()
			if got := nextBackoff(tt.from, startRetryCap); got != tt.want {
				t.Errorf("nextBackoff(%s) = %s, want %s", tt.from, got, tt.want)
			}
		})
	}
}

// flakyBao is an OpenBao whose first refuse logins answer 503, the way a
// proxy answers while a NetworkPolicy has not admitted the pod, then log in
// and serve the secret of the Instagram token.
type flakyBao struct {
	mu     sync.Mutex
	refuse int
	logins int
}

func (f *flakyBao) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/login") {
		f.logins++
		if f.logins <= f.refuse {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"errors":["not ready"]}`))
			return
		}
		_, _ = w.Write([]byte(`{"auth":{"client_token":"bao-tok","lease_duration":3600}}`))
		return
	}
	if r.Header.Get("X-Vault-Token") != "bao-tok" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	_, _ = w.Write([]byte(`{"data":{"data":{"access_token":"ig-tok","refreshed_at":"` +
		time.Now().UTC().Format(time.RFC3339) + `"},"metadata":{"version":1}}}`))
}

// TestRunReachesReadyAfterOpenBaoRefusedTheFirstLogins uses the real
// openbao.Client and token store against a fake OpenBao that rejects the
// first logins, like the pod's first calls before its NetworkPolicy admits it.
func TestRunReachesReadyAfterOpenBaoRefusedTheFirstLogins(t *testing.T) {
	t.Parallel()

	bao := &flakyBao{refuse: 2}
	server := httptest.NewServer(bao)
	t.Cleanup(server.Close)

	jwt := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(jwt, []byte("jwt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	client := openbao.New(server.URL, openbao.Kubernetes{AuthPath: "k8s", Role: "feed", JWTFile: jwt}, discardLogger())

	a := newTestAppWithSyncer(&fakeMeta{}, &fakeTokenSource{}, time.Hour)
	a.syncer.Tokens = &instagram.TokenStore{
		Store: client, Path: "kv/data/feed", AccessTokenKey: "access_token", RefreshedAtKey: "refreshed_at",
		RefreshAge: time.Hour, Logger: discardLogger(), Now: time.Now,
	}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	a.run(ctx)

	bao.mu.Lock()
	logins := bao.logins
	bao.mu.Unlock()
	if !a.ready.Load() {
		t.Error("ready = false, want true after the refused logins")
	}
	if logins != 3 {
		t.Errorf("logins = %d, want 3: two refused, one accepted", logins)
	}
}
