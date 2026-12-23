// SPDX-License-Identifier: Apache-2.0

package ratelimit_test

import (
	"testing"
	"time"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/ratelimit"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newClock() *clock { return &clock{t: time.Unix(1_800_000_000, 0)} }

func TestBurstRefillAndWait(t *testing.T) {
	t.Parallel()
	c := newClock()
	l := ratelimit.New(5, 10*time.Minute, 10, c.now)
	for i := range 5 {
		if ok, _ := l.Take("a"); !ok {
			t.Fatalf("take %d refused", i)
		}
	}
	ok, wait := l.Take("a")
	if ok || wait != 2*time.Minute {
		t.Fatalf("ok %v wait %v, want refused and 2m", ok, wait)
	}
	if ok, _ := l.Take("b"); !ok {
		t.Error("another key is limited")
	}
	c.t = c.t.Add(time.Minute)
	if ok, wait := l.Take("a"); ok || wait != time.Minute {
		t.Errorf("after 1m: ok %v wait %v", ok, wait)
	}
	c.t = c.t.Add(time.Minute)
	if ok, _ := l.Take("a"); !ok {
		t.Error("one token should be back after 2m")
	}
	if ok, _ := l.Take("a"); ok {
		t.Error("only one token came back")
	}
}

func TestRefillStopsAtBurst(t *testing.T) {
	t.Parallel()
	c := newClock()
	l := ratelimit.New(2, time.Minute, 10, c.now)
	l.Take("a")
	c.t = c.t.Add(24 * time.Hour)
	l.Take("a")
	l.Take("a")
	if ok, _ := l.Take("a"); ok {
		t.Error("more than burst allowed after a long pause")
	}
}

func TestSweepDropsFullBuckets(t *testing.T) {
	t.Parallel()
	c := newClock()
	l := ratelimit.New(1, time.Second, 100, c.now)
	l.Take("a")
	l.Take("b")
	if l.Len() != 2 {
		t.Fatalf("len %d", l.Len())
	}
	c.t = c.t.Add(2 * time.Minute)
	l.Take("c")
	if l.Len() != 1 {
		t.Errorf("len %d after sweep, want 1", l.Len())
	}
}

func TestFullMapEvictsAndStaysBounded(t *testing.T) {
	t.Parallel()
	c := newClock()
	l := ratelimit.New(1, time.Hour, 3, c.now)
	for _, k := range []string{"a", "b", "c", "d", "e", "f"} {
		if ok, _ := l.Take(k); !ok {
			t.Fatalf("first take of %s refused", k)
		}
		if l.Len() > 3 {
			t.Fatalf("len %d above max", l.Len())
		}
	}
}
