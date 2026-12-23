// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"net/http"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/httpserver"
)

// AdminHandler is the feed service's administrative HTTP handler: GET
// /healthz, GET /readyz and GET /metrics, nothing else. It is served on a
// second listener, so a Prometheus scrape reaches the pod without the posts
// routes beside it.
func (a *App) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	a.health.Handle(mux)
	mux.Handle("GET /metrics", a.metricsHandler)
	return httpserver.Chain(mux, httpserver.RequestID(), httpserver.Recover(a.logger))
}
