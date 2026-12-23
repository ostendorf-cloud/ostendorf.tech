// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"context"
	"math/rand/v2"
	"time"
)

const (
	// startRetryFirst is the wait after the first failed sync before the first
	// success. The first call to OpenBao is often refused for about two
	// seconds while the cluster admits a new pod through its NetworkPolicy.
	startRetryFirst = time.Second
	// startRetryCap caps the doubling wait before the first success.
	startRetryCap = 30 * time.Second
)

// run is the background loop Start launches: sync, then wait, forever
// until ctx is done. A failed cycle is logged and never costs the last
// good feed, which Syncer.Sync already guarantees never gets replaced by
// nothing.
//
// Until one sync has succeeded, the wait starts at retryFirst and doubles up
// to retryCap, so a pod whose first call to OpenBao is refused turns ready
// within seconds. After the first success the wait is the sync interval;
// a later failure keeps that interval and readiness stays true.
func (a *App) run(ctx context.Context) {
	backoff := a.retryFirst
	for {
		err := a.syncer.Sync(ctx)
		if err == nil {
			a.ready.Store(true)
			a.metrics.recordSync(nil)
		}

		wait := jitter(a.interval)
		if !a.ready.Load() {
			wait = jitter(backoff)
			backoff = nextBackoff(backoff, a.retryCap)
		}
		// A cycle the shutdown cut short did not finish: no log, no count.
		if err != nil && ctx.Err() == nil {
			a.logger.Warn("feed sync failed, keeping the last feed", "error", err.Error(), "posts", len(a.feed.Posts()), "retry_in", wait)
			a.metrics.recordSync(err)
		}
		if !sleep(ctx, wait) {
			return
		}
	}
}

// nextBackoff doubles d and caps it at limit.
func nextBackoff(d, limit time.Duration) time.Duration {
	return min(d*2, limit)
}

// jitter keeps a restarted pod from hitting Meta and OpenBao on the same
// schedule as the one it replaced.
func jitter(d time.Duration) time.Duration {
	return d + time.Duration(rand.Int64N(int64(d/10)+1)) //nolint:gosec // jitter of a retry timer, not a secret
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
