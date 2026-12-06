# charts

`charts/ostendorf.tech/` is the Helm chart for all three parts. See
`charts/ostendorf.tech/README.md`.

- A Deployment, Service and ServiceAccount each for the frontend, the API and the feed.
- Each part also has a metrics Service (`templates/service-metrics.yaml`): port `metrics`
  only, `type: ClusterIP` fixed, one extra label `ostendorf.tech/service: metrics`. The main
  Services carry only `http`. The chart has no `admin` port name. govue's `ADMIN_ADDR` is the
  one place the old name stays, fed by `metricsListenAddr`.
- The Ingress or HTTPRoute: `/api` to the API, `/` to the frontend.
- One NetworkPolicy per part. All three admit their metrics port from
  `networkPolicy.scraper.from`, `frontend.networkPolicy.scraper.from` and
  `feed.networkPolicy.scraper.from`, through the `scraperRule` helper of the
  `ostendorf-netpol` library chart. The rule is always on while the policy is on, and an
  empty list fails the render.
- `metrics.serviceMonitor.enabled` renders a ServiceMonitor for the API, the frontend and
  the feed (while `feed.enabled`), port `metrics`, path `/metrics`, selecting the metrics
  Services. It is off by default.
- The library comes from ghcr. `task helm:deps` builds it into `charts/ostendorf.tech/charts/`,
  which is gitignored, and no `Chart.lock` is committed.
- `scripts/validate-chart.sh` renders it for its default values and every documented
  non-default combination. It also runs a must-fail set proving every render-time `fail`
  and `required` guard rejects the values it is meant to reject. `task lint:helm` and
  `task validate:kubeconform` share it.
- While `ingress.enabled` or `httpRoute.enabled` is true, `templates/deployment.yaml`
  requires `config.trustedProxies` and both the API's and the frontend's NetworkPolicy.
  The value lists the controller or Gateway pods, not the whole pod range, and
  `values.schema.json` refuses a prefix length 0. Chart tests use `10.42.1.10/32` as the
  example, never a whole cluster range.
- The `operator` values become the frontend's `OPERATOR_*` variables. Five are required,
  the chart has no default and `templates/deployment-frontend.yaml` fails the render naming
  each empty or blank one. Every test suite reads `tests/fixtures/operator.yaml`, and
  `scripts/validate-chart.sh` passes it to every helm call. Set `postalCode` with
  `--set-string`, because `--set` turns digits into a number.
- `config.contactTo` is required too and has no default. `templates/deployment.yaml` fails
  the render naming it when empty, and the schema marks it required. The same fixture
  carries an `example.test` value for it.
- The chart enforces a single API replica at render time and runs the API with
  `strategy.type: Recreate`. See `cmd/api/AGENTS.md`.
- Image and compose details are in `docs/images-and-compose.md`.
