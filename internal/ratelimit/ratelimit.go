// SPDX-License-Identifier: Apache-2.0

// Package ratelimit is a token bucket limiter keyed by string. The key map is bounded:
// a sweep drops buckets that are full again, and a full map evicts one key to make room.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

const (
	sweepEvery   = time.Minute
	noRefillWait = sweepEvery
)

type bucket struct {
	tokens    float64
	touchedAt time.Time
}

// Limiter allows burst requests per key, refilled evenly over a period. It is safe for
// concurrent use.
type Limiter struct {
	now func() time.Time

	mu              sync.Mutex
	burst           float64
	refillPerSecond float64
	maxKeys         int
	buckets         map[string]*bucket
	lastSweptAt     time.Time
}

// New returns a limiter that allows burst requests per period for each key and tracks at most
// maxKeys keys. now may be nil for the wall clock.
func New(burst int, per time.Duration, maxKeys int, now func() time.Time) *Limiter {
	if maxKeys < 1 {
		maxKeys = 1
	}
	if per <= 0 {
		per = time.Second
	}
	if now == nil {
		now = time.Now
	}
	return &Limiter{
		now:             now,
		burst:           float64(burst),
		refillPerSecond: float64(burst) / per.Seconds(),
		maxKeys:         maxKeys,
		buckets:         make(map[string]*bucket),
	}
}

// Take uses one token of key. When none is left it reports false and how long until one is.
func (l *Limiter) Take(key string) (ok bool, wait time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.maybeSweep(now)
	b, tracked := l.buckets[key]
	if !tracked {
		b = l.start(key, now)
	}
	b.tokens = l.refill(b.tokens, now.Sub(b.touchedAt))
	b.touchedAt = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, l.wait(b.tokens)
}

// Len is the number of tracked keys.
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

func (l *Limiter) start(key string, now time.Time) *bucket {
	if len(l.buckets) >= l.maxKeys {
		for existing := range l.buckets {
			delete(l.buckets, existing)
			break
		}
	}
	b := &bucket{tokens: l.burst, touchedAt: now}
	l.buckets[key] = b
	return b
}

func (l *Limiter) maybeSweep(now time.Time) {
	if now.Sub(l.lastSweptAt) < sweepEvery && len(l.buckets) < l.maxKeys {
		return
	}
	for key, b := range l.buckets {
		if l.refill(b.tokens, now.Sub(b.touchedAt)) >= l.burst {
			delete(l.buckets, key)
		}
	}
	l.lastSweptAt = now
}

func (l *Limiter) refill(tokens float64, elapsed time.Duration) float64 {
	if elapsed < 0 {
		elapsed = 0
	}
	return math.Min(l.burst, tokens+elapsed.Seconds()*l.refillPerSecond)
}

func (l *Limiter) wait(tokens float64) time.Duration {
	if l.refillPerSecond <= 0 {
		return noRefillWait
	}
	return time.Duration(math.Ceil((1 - tokens) / l.refillPerSecond * float64(time.Second)))
}
