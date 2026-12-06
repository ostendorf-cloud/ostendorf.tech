package feed

import (
	"net/http"

	"github.com/ostendorf-cloud/govue/metrics"
)

// The values of the result label of ostendorf_tech_feed_syncs_total. The
// label is a fixed enum: never an error text, a post or a token.
const (
	// syncOK is a cycle that obtained a usable token and completed a call to
	// Meta, even one that found zero posts.
	syncOK = "ok"
	// syncError is a cycle that failed for any reason.
	syncError = "error"
)

// syncMetrics counts what the sync loop does. This file is the one place the
// feed service builds its metrics, so the domain code in sync.go only calls
// record.
type syncMetrics struct {
	syncs *metrics.CounterVec
}

// newMetrics builds the registry of one App, registers the sync counter in
// it and returns the counter with the handler that serves the registry. Both
// series start at zero, so a rate over them has a value before the first
// cycle. Every call builds a fresh registry, so a second App never panics on
// a duplicate name.
func newMetrics() (*syncMetrics, http.Handler) {
	registry := metrics.NewRegistry()
	m := &syncMetrics{syncs: metrics.NewCounterVec(registry, "ostendorf_tech_feed_syncs_total",
		"Finished cycles of the feed sync loop, by result.",
		metrics.Label{Name: "result", Values: []string{syncOK, syncError}})}
	for _, result := range []string{syncOK, syncError} {
		m.syncs.Add(0, result)
	}
	return m, metrics.Handler(registry)
}

// recordSync counts one finished cycle: ok when err is nil, error otherwise.
func (m *syncMetrics) recordSync(err error) {
	if err != nil {
		m.syncs.Inc(syncError)
		return
	}
	m.syncs.Inc(syncOK)
}
