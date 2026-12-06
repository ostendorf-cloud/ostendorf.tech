package feed

import (
	"net/http"

	"github.com/ostendorf-cloud/govue/middleware"
)

// AdminHandler is the feed service's administrative HTTP handler: GET
// /healthz, GET /readyz and GET /metrics, nothing else. It is served on a
// second listener (cfg.AdminListenAddr, httpserver.RunMetrics in cmd/feed), so
// a Prometheus scrape reaches the pod without the posts routes beside it.
// The chain is the same short one internal/webapp's admin handler uses: only
// Recover and RequestID.
func (a *App) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	a.health.Handle(mux)
	mux.Handle("GET /metrics", a.metricsHandler)
	return middleware.Chain(mux, middleware.Recover(a.logger), middleware.RequestID(a.logger))
}
