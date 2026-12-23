// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/metrics"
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

// syncMetrics counts what the sync loop does.
type syncMetrics struct {
	syncs *prometheus.CounterVec
}

// newMetrics builds the registry of one App with the request series and the
// sync counter. Both result series start at zero, so a rate over them has a
// value before the first cycle. Every call builds a fresh registry.
func newMetrics() (*syncMetrics, *metrics.Registry) {
	registry := metrics.New()
	m := &syncMetrics{syncs: prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "ostendorf_tech_feed_syncs_total",
		Help: "Finished cycles of the feed sync loop, by result.",
	}, []string{"result"})}
	registry.MustRegister(m.syncs)
	for _, result := range []string{syncOK, syncError} {
		m.syncs.WithLabelValues(result).Add(0)
	}
	return m, registry
}

// recordSync counts one finished cycle: ok when err is nil, error otherwise.
func (m *syncMetrics) recordSync(err error) {
	if err != nil {
		m.syncs.WithLabelValues(syncError).Inc()
		return
	}
	m.syncs.WithLabelValues(syncOK).Inc()
}
