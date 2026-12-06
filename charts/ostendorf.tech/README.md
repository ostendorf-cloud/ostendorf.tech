# ostendorf-tech

Installs [ostendorf.tech](https://github.com/ostendorf-cloud/ostendorf.tech) on a Kubernetes
cluster.

## Parts

The site is three workloads, each with its own `Deployment`, `Service` and `ServiceAccount`:

| Part | Image (`repository`) | What it does | Values |
| --- | --- | --- | --- |
| frontend | `ghcr.io/ostendorf-cloud/ostendorf-tech-frontend` | Serves the static pages with govue's `frontend` package, counts page views | `frontend.*` |
| api | `ghcr.io/ostendorf-cloud/ostendorf-tech-api` | The contact form and the feed proxy | top level (`image`, `replicaCount`, `service`, `resources`, `goMemLimit`, probes, `networkPolicy`, `existingSecret`) |
| feed | `ghcr.io/ostendorf-cloud/ostendorf-tech-feed` | Reads the Instagram feed from Meta | `feed.*` |

All three images share one version tag, the chart's `appVersion`, and are deployed together:
a release publishes all three, and `image.tag`, `frontend.image.tag` and `feed.image.tag`
default to the same value. Set a tag on one part only for a short experiment, never in
production.

The top level values are the API's, the former single website `Deployment`, so existing
values files keep working. Breaking changes of the split:

- `image.repository` now defaults to the API image, not `ghcr.io/ostendorf-cloud/ostendorf.tech`.
- The website `Deployment`, `Service` and `ServiceAccount` are now named
  `<release>-ostendorf-tech-api`. Their selector labels use
  `app.kubernetes.io/name: ostendorf-tech-api`.
- `ingress.hosts[].paths` is gone: the routing is fixed, see "External routing".
- `feed.image.repository` now defaults to `ghcr.io/ostendorf-cloud/ostendorf-tech-feed`, not
  `ghcr.io/ostendorf-cloud/ostendorf.tech-feed`, the name the three images share.
- The API no longer reads `UMAMI_*`: the frontend counts page views.

`config` is shared. The frontend and the API read the same site address, listen addresses,
log level, trusted proxies and general rate limit from it. The frontend never sets
`FRONTEND_DEV_API_PROXY`: that variable points the frontend at a development API and is for a
developer's machine only. No value can set it, and `tests/no_dev_proxy_test.yaml` asserts it is
absent from every Deployment in every rendered combination.

The frontend holds no secret. Its `Deployment` has no `secretKeyRef`, no `envFrom` and no
volume, and `tests/deployment_frontend_test.yaml` asserts it.

## Prerequisites

- Kubernetes 1.27 or newer.
- A `Secret` already in the target namespace, created by your own secret manager operator,
  carrying the contact form's challenge key and SMTP credentials (see "Secrets" below). This
  chart never creates that `Secret` itself.
- Only if `httpRoute.enabled` is set: the Gateway API CRDs and a running `Gateway` with a
  listener that allows this release's namespace. See "External routing" below; this chart
  ships neither.
- Only if `feed.enabled` is set: a reachable OpenBao installation and a Meta access token
  already written into it. See "Feed service" below; a default install needs neither.
- Only if `metrics.serviceMonitor.enabled` is set: the `ServiceMonitor` CRD of the Prometheus
  Operator. See "Health, readiness and metrics" below. This chart ships no CRD.
- The chart depends on the library chart `ostendorf-netpol`
  (`oci://ghcr.io/ostendorf-cloud/charts`) for the `scraperRule` helper only. It renders no
  object of its own. A checkout fetches it with `helm dependency build charts/ostendorf.tech`
  (`task helm:deps`). The published chart carries it.

## Installing

```sh
helm install ostendorf-tech charts/ostendorf.tech \
  --set existingSecret.name=ostendorf-tech-secrets \
  --set operator.name="Example Operator" \
  --set operator.street="Example Street 1" \
  --set-string operator.postalCode=12345 \
  --set operator.city=Exampletown \
  --set operator.email=operator@example.org \
  --set config.contactTo=inbox@example.test
```

The five `operator` values and `config.contactTo`, the recipient of every contact mail, are
required: the chart has no default for either, and an empty one fails the render naming it.
See "Operator" below. The values above are made up.

The chart has no usable default for `existingSecret.name`: no name could ever point at a
`Secret` that actually exists on your cluster. Leaving it empty fails `helm install`,
`helm upgrade` and `helm template` at render time, with a message naming `existingSecret.name`
and why it is needed, rather than installing a site whose contact form answers 503.

`config.allowPlainHttp` must stay `false` while `config.siteUrl` is an `https` URL. It turns
HSTS off, which a site served over `https` must keep. `templates/deployment.yaml` rejects that
combination at render time. Set it only for a plain `http` development run, with a plain `http`
`config.siteUrl`.

`config.trustedProxies` must be set once `ingress.enabled` or `httpRoute.enabled` is true. Left
empty behind this chart's own `Ingress` or `HTTPRoute`, every request is attributed to the pod
IP of the ingress controller or Gateway, which collapses every rate limiter into one shared
bucket for the whole site instead of one per visitor. `templates/deployment.yaml` rejects an
install or template render that leaves this empty while either is true, with a message naming
the consequence.

The value lists the pods of the ingress controller or Gateway, as a comma separated list of
addresses or CIDRs, for example `10.42.1.10/32` or a small range that only those pods use. It
does not name the whole pod range or the whole Service range of the cluster: every client IP
header from any other pod would then be believed. `values.schema.json` refuses a range with the
prefix length 0, such as `0.0.0.0/0` or `::/0`, because it names every address. Any
character other than a digit after the `/0` counts as the end of the entry, because the app
trims more than ASCII whitespace around an entry. Where the
controller pods get new addresses on a restart, use the narrowest range that covers them.

While a route is on, `networkPolicy.enabled` and `frontend.networkPolicy.enabled` must be true
too, so the http port of the API and the frontend admits the ingress controller or Gateway
only. See "NetworkPolicy" below.

This chart is also published as an OCI artifact, at
`oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech`, versioned in lock-step with every release:

```sh
helm install ostendorf-tech oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech --version <version> \
  --set existingSecret.name=ostendorf-tech-secrets \
  --values operator.yaml
```

`operator.yaml` holds the `operator` block, see "Operator" below.

or pull it without installing:

```sh
helm pull oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech --version <version>
```

## Operator

The imprint, the privacy page and the contact channels name the operator of the site: the
person or company behind it. Those facts are not in the repository or the images. They come
from the `operator` values, which the chart feeds into the frontend's `OPERATOR_*` variables.
The API and the feed read none of them.

| Value | Variable | Required |
| --- | --- | --- |
| `operator.name` | `OPERATOR_NAME` | yes |
| `operator.street` | `OPERATOR_STREET` | yes |
| `operator.postalCode` | `OPERATOR_POSTAL_CODE` | yes |
| `operator.city` | `OPERATOR_CITY` | yes |
| `operator.email` | `OPERATOR_EMAIL` | yes |
| `operator.country` | `OPERATOR_COUNTRY` | no |
| `operator.phone` | `OPERATOR_PHONE` | no |
| `operator.representative` | `OPERATOR_REPRESENTATIVE` | no |
| `operator.register` | `OPERATOR_REGISTER` | no |
| `operator.vatId` | `OPERATOR_VAT_ID` | no |
| `operator.contentResponsible` | `OPERATOR_CONTENT_RESPONSIBLE` | no |
| `operator.dataProtection` | `OPERATOR_DATA_PROTECTION` | no |

- The chart ships no default, because a made up address on a legal page is worse than none.
- An empty or blank required value fails `helm install`, `helm upgrade` and `helm template`.
  A value of only whitespace counts as blank. The message names every such value.
- The frontend validates the values again. It refuses to start when a required one is
  missing or a placeholder such as `TODO`.
- Every value is a string of at most 300 characters without a control character, and the
  schema rejects any other key. Set a numeric looking value with `--set-string`, for example
  `--set-string operator.postalCode=12345`, or from a values file. With `--set` the value
  becomes a number and the install fails.
- An optional value that is empty leaves its variable out of the Deployment.

What the pages show:

- Name, street, postal code and city are on the imprint and the privacy page. The email is
  there too, and on the contact channels and the services link.
- `operator.country` is shown under the address.
- `operator.phone` is shown on the imprint and the privacy page, and as the phone and
  WhatsApp channels. Give it in international format. Without it, those lines and channels
  are left out.
- `operator.vatId` is shown in the imprint. Without it, the VAT section is left out.
- `operator.contentResponsible` replaces the name in the imprint section on who is
  responsible for the content. The address stays the operator's.
- `operator.representative`, `operator.register` and `operator.dataProtection` reach the
  frontend, but no page shows them.

## Secrets

Every secret-shaped setting is read from one existing `Secret`, named by
`existingSecret.name`, key by key. This chart never offers a values-driven way to create its
own `Secret` from plaintext values: the `Secret` itself comes from your own secret manager
operator (OpenBao, External Secrets, SOPS, or similar), and this chart only ever references it
by name.

| Env var | `values.yaml` key | Default key in the Secret | Required |
| --- | --- | --- | --- |
| `CHALLENGE_KEY_FILE` | `existingSecret.challengeKeyKey` | unset (omitted) | No |
| `CHALLENGE_KEY_PREVIOUS_FILE` | `existingSecret.challengeKeyPreviousKey` | unset (omitted) | No |
| `SMTP_USERNAME_FILE` | `existingSecret.smtpUsernameKey` | unset (omitted) | No |
| `SMTP_PASSWORD_FILE` | `existingSecret.smtpPasswordKey` | unset (omitted) | No |

Every key left unset omits the corresponding environment variable entirely, rather than
referencing a key that may not exist in your `Secret`. `config.smtpHost` is empty by
default, so a default install answers 503 `not_configured` on both contact routes, and every
other page keeps working. The contact form needs `CHALLENGE_KEY`, `config.smtpHost` and, for a
server with SMTP AUTH, both credentials. Every key is mounted read only from the `Secret` as
a file, mode `0440` for the pod's `fsGroup`: the challenge keys under `/run/secrets/challenge`
(`current`, `previous`), the SMTP keys under `/run/secrets/smtp`. The API reads them through
their `_FILE` twins, so no secret value is in the container's environment. The previous
challenge key without the current one fails the render. The SMTP keys go together: one
without the other stops the API at startup. With `config.smtpHost` set and neither
credential, govue sends without SMTP AUTH, which a submission server that requires it
refuses. The website holds no CSRF key and no session any more: the contact form is govue's
stateless one.

This chart never handles the Meta access token the feed service needs at all any more: it
lives in OpenBao, read by the feed service itself, never through a Kubernetes `Secret` or a
value in this chart. The only feed secret the chart can reference is the OpenBao token of the
`token` auth method, and only as an existing `Secret`. See "Feed service" below.

## Rotating the challenge key

Set `existingSecret.challengeKeyPreviousKey` to the key `CHALLENGE_KEY` previously pointed at,
in the same render that moves `existingSecret.challengeKeyKey` to the new one. A proof of work
challenge issued just before the rotation is still accepted for as long as both keys are
present; govue's proof of work signs new challenges with the first key only. Remove
`challengeKeyPreviousKey` again once the challenge TTL (10 minutes) has safely passed.

Every key is at least 32 random bytes, hex encoded, for example:

```sh
openssl rand -hex 32
```

## Replicas

The frontend is stateless: `frontend.replicaCount` defaults to 1, more is allowed, and its
`Deployment` rolls (`RollingUpdate`). The rest of this section is about the API.

`replicaCount` stays at 1. govue's contact form keeps its per client rate limits, its global
mail ceiling and its proof of work replay set in the memory of one process. A second replica, or
two pods briefly coexisting during an ordinary rolling update, has its own copy of each: every
budget doubles, the mail ceiling included, and a solved challenge can be used once per pod.
`templates/deployment.yaml` rejects a higher value at render time and runs the Deployment with
`strategy.type: Recreate`, so a rollout never lets two pods coexist either. Raising
`replicaCount` above 1 is possible only once those move to a shared store.

`replicaCount: 0` is deliberately still allowed. Stopping the site entirely, for a maintenance
window or to pause the deployment, is a legitimate and intentional use of `replicaCount` that
the single-pod guard above was never meant to prevent: it guards against more than one pod
existing, not against zero, and scaling back up from 0 is a normal start, not a rolling update,
so it raises no second-pod risk either.

## Health, readiness and metrics

`/healthz`, `/readyz` and `/metrics` are served on a second listener, the metrics listener
(`service.metricsPort`/`config.metricsListenAddr`, default `8081`, rendered into govue's
`ADMIN_ADDR`), never on the public `service.port`: `templates/deployment.yaml`'s
`startupProbe`, `livenessProbe` and `readinessProbe` all point at the `metrics` container port,
and `templates/ingress.yaml` only ever routes to the http ports. The frontend has the same
contract on `frontend.service.metricsPort`: `templates/deployment-frontend.yaml` probes
`/healthz` (liveness, and startup when enabled) and `/readyz` (readiness) on its `metrics`
port.

Each workload has its own extra `Service` for that port (`templates/service-metrics.yaml`):
the API's, the frontend's and, while `feed.enabled` is true, the feed's. It is named
`<fullname>-metrics`, carries only the port `metrics`, and has `type: ClusterIP`, fixed and not
configurable. It has one extra label, `ostendorf.tech/service: metrics`, which the main
`Service` of a part never carries. The main `Service`s carry only the port `http`.
`metrics.serviceMonitor.enabled` renders one `ServiceMonitor` for each of them
(`templates/servicemonitor.yaml`). Each has one endpoint: the Service port `metrics`, the path
`/metrics`. It selects the metrics `Service` by the selector labels of its part plus the extra
label, so it never matches a main `Service`.

- `metrics.serviceMonitor.enabled` defaults to `false`. The `ServiceMonitor` CRD of the
  Prometheus Operator is needed only while it is `true`.
- `metrics.serviceMonitor.interval` is a Prometheus duration such as `30s`. Empty leaves the
  field out, so the scrape interval of the Prometheus applies.
- `metrics.serviceMonitor.labels` is a map of extra labels on every object, for example the
  label your Prometheus selects monitors by. A key that the chart also sets takes the value
  from `labels`.
- The feed's `ServiceMonitor` renders only while `feed.enabled` is true.
- The `NetworkPolicy` of each part must admit the scraper. See `networkPolicy.scraper.from`
  under "NetworkPolicy" below.

```yaml
metrics:
  serviceMonitor:
    enabled: true
    interval: 30s
    labels:
      release: prometheus
```

The feed service has two listeners too: `feed.service.port` (default `8080`) for the posts API
and `feed.service.metricsPort` (default `8081`, named `metrics` on the container and on its own
metrics `Service`) for `/healthz`, `/readyz` and `/metrics`. Both listeners answer the two
probes, and `/metrics`, with the counter
`ostendorf_tech_feed_syncs_total{result="ok"|"error"}` of finished sync cycles, is served on
the metrics port only. The probes use the metrics port. The feed's `NetworkPolicy` admits only
the API on the http port and only the scraper on the metrics port. It has a different, deliberate probe
contract from the API: `/healthz` always passes while the process is up, and `/readyz` fails
until the feed service has actually obtained a usable OpenBao token and completed one sync
cycle against Meta. A cycle that reaches Meta and comes back with zero posts still counts: an
Instagram account with nothing posted is a real, permanently empty feed, not a readiness
failure. A feed pod that cannot reach OpenBao or Meta therefore sits at `0/1` ready, never
answering readiness traffic, rather than crash-looping: `templates/deployment-feed.yaml`'s
`livenessProbe` points at `/healthz` and its `readinessProbe` at `/readyz`, never the reverse.
This is a deliberate design choice, not a bug: putting the readiness check on the liveness
probe would restart a pod for merely being unready, and putting the liveness check on the
readiness probe would report ready immediately and defeat the whole point of the gate.

## External routing

This chart reaches external traffic to its `Service`s two ways, chosen by
`ingress.enabled` and `httpRoute.enabled`. Both default to `false`: a default install creates
neither, reachable only from inside the cluster, until one is deliberately turned on. They are
mutually exclusive: turning both on fails the install or upgrade with a readable message
naming which one to turn off, enforced once in `templates/deployment.yaml`, the one template
that always renders regardless of which routing flag is set.

The routing is fixed and the same for every host:

| Path | Match | Backend | Port |
| --- | --- | --- | --- |
| `/api` | `Prefix` (`Ingress`), `PathPrefix` (`HTTPRoute`) | the API's `Service` | `service.port` (`http`) |
| `/` | `Prefix` (`Ingress`), `PathPrefix` (`HTTPRoute`) | the frontend's `Service` | `frontend.service.port` (`http`) |

The longest prefix wins, so `/api` reaches the API whatever the order. The metrics ports are
never routed, and the feed service is never reachable from outside.

### Ingress

Set `ingress.enabled: true`. `ingress.hosts` names the hosts, each with the two routes above,
and `ingress.tls` carries the certificate configuration directly on the `Ingress` object: this
chart owns that configuration. `ingress.enabled: true` also requires `config.trustedProxies`
and both NetworkPolicies; see "Installing" above and "NetworkPolicy" below for why.

### Gateway API HTTPRoute

Set `httpRoute.enabled: true`, `httpRoute.parentRefs.name` and `httpRoute.parentRefs.namespace`
to the `Gateway` this release attaches to. The namespace is required, not optional the way
`ingress.className` is: a `Gateway` is almost always platform owned and lives in a different
namespace than this release, and the Gateway API's own default for an unset
`parentRefs.namespace` is the `HTTPRoute`'s own namespace, normally wrong here.

`httpRoute.enabled: true` also requires `config.trustedProxies` and both NetworkPolicies, the
same as an `Ingress`. Their `ingressController.namespaceSelector` then names the namespace of
the `Gateway`.

This chart never creates the `Gateway` and never ships the Gateway API CRDs (`Gateway`,
`HTTPRoute` and the rest): both are cluster-level prerequisites, installed and operated once
per cluster by the cluster operator, same as any other CRD (see `kubernetes-conventions`'s
`install-crds` convention), outside this chart. The `Gateway`'s own `allowedRoutes` decides
whether it actually accepts this `HTTPRoute`; a `httpRoute.enabled: true` release that the
`Gateway` does not allow installs without error but never actually receives traffic.

Unlike `Ingress`, an `HTTPRoute` carries no `tls` field of its own. TLS terminates on the
`Gateway`'s listener instead, which the cluster operator, not this chart, owns and configures;
`httpRoute.hostnames` only has to match a hostname the listener itself already serves for
traffic to reach this `HTTPRoute` at all.

Routing itself is fixed to the two rules above, on the http ports, never a metrics port: no
values-driven way to add a backend or a per-path rule. The `HTTPRoute` has one rule per path,
each with an explicit `PathPrefix` match.

`httpRoute.hostnames` is a list because `HTTPRoute` itself accepts more than one hostname for
the one set of rules above; this chart's own site is a single public domain, so it is set up
front to one hostname in practice, not resolved per request.

## Feed service

The home page's Impressionen section is loaded from a second, independent workload: the feed
service (`cmd/feed`), with its own `Deployment` (`templates/deployment-feed.yaml`), `Service`
(`templates/service-feed.yaml`), `ServiceAccount` (`templates/serviceaccount-feed.yaml`) and
`NetworkPolicy` (`templates/networkpolicy.yaml`), separate from the API's own. It needs its
own `ServiceAccount` because it authenticates to OpenBao through the Kubernetes auth method,
using that `ServiceAccount`'s own projected token as the login credential; the API's and the
frontend's `ServiceAccount`s have no use for that identity and keep
`automountServiceAccountToken: false` either way.

`feed.enabled` guards all four of those objects and defaults to `false`. A feed pod needs a
reachable OpenBao installation and a Meta access token already written into it by hand before it
becomes ready at all; without either, it sits at `0/1` ready forever, which is otherwise the only
thing a default install of this chart would produce. With `feed.enabled: false`, the site
works fully and simply renders no Impressionen section, exactly its existing behaviour for an
unreachable or empty feed service. Turn it on only once OpenBao and that token are actually in
place:

```sh
helm install ostendorf-tech charts/ostendorf.tech \
  --set existingSecret.name=ostendorf-tech-secrets \
  --set feed.enabled=true \
  --set feed.config.openBaoAddr=https://openbao.openbao.svc.cluster.local:8200 \
  --set feed.config.openBaoRole=ostendorf-tech-feed
```

`feed.config.openBaoAddr` and `feed.config.openBaoRole` are required once `feed.enabled` is
true, with no default: no value could ever point at an OpenBao installation, or name a role in
it, that actually exists on your cluster. Leaving either empty while `feed.enabled` is true fails
`helm install`, `helm upgrade` and `helm template` at render time, with a message naming the
missing value and why it is needed, the same pattern `existingSecret.name` already uses above.
The role and its OpenBao policy are created once, by hand, in OpenBao itself; this chart only
references the role by name.

`feed.config.openBaoAuthMethod` picks how the feed service logs in. `kubernetes`, the default,
is the method for a cluster and is described above. `token` is meant for tests: the feed service
then sends a fixed OpenBao token as `X-Vault-Token` and never renews it. Once it expires or is
revoked, OpenBao answers 403, the pod stays `0/1` ready, and only a new token and a restart help.
The token comes only from an existing Secret, never from a value: `values.schema.json` has no
field that could carry it and refuses any key under `feed.openBaoToken` other than the two below.

```sh
helm install ostendorf-tech charts/ostendorf.tech \
  --set existingSecret.name=ostendorf-tech-secrets \
  --set feed.enabled=true \
  --set feed.config.openBaoAddr=https://openbao.openbao.svc.cluster.local:8200 \
  --set feed.config.openBaoAuthMethod=token \
  --set feed.openBaoToken.existingSecret=feed-openbao-token \
  --set feed.openBaoToken.existingSecretKey=token
```

A mixed configuration fails at render time: the token method without
`feed.openBaoToken.existingSecret` or with an empty `existingSecretKey`, the token method with
`feed.config.openBaoRole` set, and the kubernetes method with `feed.openBaoToken.existingSecret`
set. With the token method, no `OPENBAO_ROLE`, `OPENBAO_AUTH_PATH` or `OPENBAO_JWT_FILE` is
rendered and no projected token is mounted.

The Instagram access token lives in one KV v2 secret at `feed.config.openBaoSecretPath`, under
the key `feed.config.openBaoSecretKeyAccessToken` (default `access_token`), with the time of its
last refresh under `feed.config.openBaoSecretKeyRefreshedAt` (default `refreshed_at`, RFC 3339).
A refresh rewrites these two keys with check-and-set on the version it read and keeps every
other key of the secret.

The policy must grant `read`, `create` and `update` on `feed.config.openBaoSecretPath` itself,
the KV v2 data path, and nothing else:

```hcl
path "<feed.config.openBaoSecretPath>" {
  capabilities = ["read", "create", "update"]
}
```

`read` is what `internal/openbao.Client.Read` calls at the start of every cycle to get the
current token and the version `Write` guards its check-and-set on. `create` and `update` are
what `Client.Write` calls to persist a refreshed token (`internal/instagram/token.go`): KV v2
draws its own line between the two at whether a version already exists at the path, and this
chart has no way to know in advance whether the by-hand secret an operator writes in once will
still be the only version by the time this policy is attached, so both are granted rather than
guessed at. No `delete`, `list`, `sudo` or `patch`, and nothing granted on the path's own
`metadata/` sibling: the service never deletes a version, never enumerates the mount, and talks
to nothing but this one `data/` path's `Read` and `Write`. A read-only policy fails the write
silently, not loudly: the refreshed token is then never persisted, so every restart falls back
to the token written in by hand, and the site dies at Meta's 60-day expiry, the exact failure
this service exists to remove.

The feed service's container image, `feed.image.repository` (default
`ghcr.io/ostendorf-cloud/ostendorf-tech-feed`), is built from the same root `Dockerfile` as the
other two images, as a separate final stage (`docker build --target feed`) rather than a
separate Dockerfile, and published by the `image-build` matrix in `.github/workflows/publish.yaml`
alongside the frontend's and the API's image jobs, all tagged from the same release so the three
images and this chart's `Chart.yaml` `appVersion` stay in lock-step.

The API reaches the feed service over `FEED_SERVICE_URL`, computed by
`templates/deployment.yaml` from the feed `Service`'s own name and `feed.service.port`
(`http://<release>-ostendorf-tech-feed:<feed.service.port>` by default). There is no values key
for it: this value must always resolve to this exact release's own feed `Service`, in the same
namespace, so there is no legitimate reason for an installer to point it elsewhere.

### Posts and memory

The feed service collects the posts of the account. `feed.config.postCount` caps the number of
posts, `0` means the maximum of 10000 (default `200`). It asks Meta for
`feed.config.postsPerRequest` posts per request (default `50`, `1` to `100`) and follows Meta's
paging cursor. The pages of one sync are fetched one after the other with a pause of 500 ms
between them (`DefaultPagePause` in `internal/instagram/client.go`). Redirects are not followed.
A 3xx, a 429 or any other 4xx from Meta ends the sync, and the last good feed stays until a
sync reads every page.

Every post is held in memory with its picture, in the feed pod and again in the API pod:

```text
live heap      ≈ base + posts × average picture size
posts          = postCount, or 10000 with postCount 0
picture size   ≈ 100 to 300 KiB for Instagram's 1080 px JPEGs, at most 4 MiB each
peak per sync  ≈ previous feed + newly downloaded pictures
without a GOMEMLIMIT the heap can grow to about 2 × live heap before a collection
```

`goMemLimit` and `feed.goMemLimit` set `GOMEMLIMIT` next to each memory limit, at about
90 percent of it by default (`172MiB` for `192Mi`, `144MiB` for `160Mi`). Go then collects
before the heap reaches the limit instead of at twice the live heap. The chart refuses a value
at or above the memory limit, and `values.schema.json` refuses a value Go cannot read. Change
both together.

The default 200 posts take about 20 to 60 MiB of live heap in each pod, which the default
`resources`, `feed.resources` and both `goMemLimit` values cover. Raise all of them before
raising `postCount`: 1000 posts take about 100 to 300 MiB in each pod. The API keeps at most
10000 posts whatever the feed service sends.

## NetworkPolicy

Each part has its own `NetworkPolicy`, guarded by its own `enabled` value:

| Part | `enabled` value | Default | Ingress from | Egress to |
| --- | --- | --- | --- | --- |
| frontend | `frontend.networkPolicy.enabled` | `false` | http port: the ingress controller (`frontend.networkPolicy.ingressController`); metrics port: the scraper (`frontend.networkPolicy.scraper.from`) | DNS (UDP and TCP 53); Umami (`frontend.networkPolicy.umami`, `port`) only while `config.umamiUrl` is set |
| api | `networkPolicy.enabled` | `false` | http port: the ingress controller (`networkPolicy.ingressController`); metrics port: the scraper (`networkPolicy.scraper.from`) | DNS (UDP and TCP 53); SMTP (`networkPolicy.smtp.cidr`, port `config.smtpPort`) only while `config.smtpHost` is set; the feed pods on `feed.service.port` only while `feed.enabled` is set |
| feed | `feed.networkPolicy.enabled` | `true`, takes effect once `feed.enabled` is true | http port: the API's pods only, on `feed.service.port`; metrics port: the scraper (`feed.networkPolicy.scraper.from`) | DNS; OpenBao; Meta on 443 (see below) |

The frontend and the API default to `false`, the feed to `true`, for one reason: the two public
parts need `ingressController.namespaceSelector`, the namespace of your ingress controller or
Gateway, and no default could name it for every cluster. A default of `true` would fail every
default render. While `ingress.enabled` or `httpRoute.enabled` is true, both policies are
required: `templates/deployment.yaml` rejects the render otherwise. The http port is then open
to the ingress controller or Gateway only. Enable them together with that selector:

```yaml
networkPolicy:
  enabled: true
  ingressController:
    namespaceSelector:
      kubernetes.io/metadata.name: ingress-nginx
frontend:
  networkPolicy:
    enabled: true
    ingressController:
      namespaceSelector:
        kubernetes.io/metadata.name: ingress-nginx
```

Render time guards, each with a message naming the value:

- `networkPolicy.enabled` and `frontend.networkPolicy.enabled` are required while
  `ingress.enabled` or `httpRoute.enabled` is true.
- `ingressController.namespaceSelector` is required when the part's policy is enabled. The
  optional `podSelector` narrows it to the controller's pods; left empty, every pod of that
  namespace is admitted.
- `networkPolicy.smtp.cidr` is required when `networkPolicy.enabled` and `config.smtpHost` are
  set: a mail server has no selector, and this chart cannot resolve a host name.
- `frontend.networkPolicy.umami` needs a `cidr`, a `namespaceSelector` or a `podSelector` when
  `frontend.networkPolicy.enabled` and `config.umamiUrl` are set.
  `frontend.networkPolicy.umami.port` is the port `config.umamiUrl` names (default `443`).

The frontend's Umami egress deviates from "the frontend needs nothing beyond DNS": page view
counting moved into the frontend, which reports every counted page to Umami from the server, so
without that one rule the counts would be dropped.

`networkPolicy.scraper.from`, `frontend.networkPolicy.scraper.from` and
`feed.networkPolicy.scraper.from` name who may reach the metrics port. Each is a raw
`NetworkPolicy` peer list, turned into one ingress rule on the metrics port, and on that port
only, by the `ostendorf-netpol.scraperRule` helper. The default is every pod of the namespace
`monitoring`, selected by the label `kubernetes.io/metadata.name`. That namespace is not
verified against the collector of your cluster, so override the list where it differs. A list
replaces the default whole. An empty list fails the render, because a rule with no peer would
admit the metrics port from every source. The first two replace the former
`networkPolicy.metrics` and `frontend.networkPolicy.metrics` selectors, which rendered no rule
while empty. The schema rejects the old keys, so an upgrade that still sets one fails instead
of falling back to the default scraper. The metrics ports are never routed from outside.

```yaml
networkPolicy:
  scraper:
    from:
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: observability
        podSelector:
          matchLabels:
            app.kubernetes.io/name: alloy
```

This is a correctness warning, not a hedge: a `NetworkPolicy` object does nothing at all on a
cluster whose CNI does not enforce `NetworkPolicy`. Such a cluster accepts and stores the object
without complaint, with no error and no warning either. Confirm your CNI actually enforces
`NetworkPolicy` before relying on this for anything.

`networkPolicy.dns` and `frontend.networkPolicy.dns` have the same defaults and the same
caveats as the feed's DNS rule below (kube-dns in `kube-system`).

### The feed's NetworkPolicy

`feed.networkPolicy.enabled` defaults to `true`, but only takes effect once `feed.enabled` is
also `true`: this organisation's clusters enforce `NetworkPolicy`, and the goal is enforcement by
the chart itself rather than by convention alone.

The one ingress rule admits traffic only from the API's own pods (matched by
`ostendorf-tech.api.selectorLabels`, in the same namespace), never the frontend's, on
`feed.service.port`. It admits no
rule for kubelet probe traffic, and needs none: per the
[Kubernetes documentation](https://kubernetes.io/docs/concepts/services-networking/network-policies/),
the exception under `ipBlock` states "traffic to and from the node where a Pod is running is
always allowed, regardless of the IP address of the Pod or the node". No conformance suite
enforces this for a `podSelector`-based default-deny policy such as this one, but it holds in
practice on the common CNIs this organisation runs, so a kubelet liveness or readiness probe,
which originates from the node, needs no ingress rule of its own here.

Three egress rules allow what the feed service actually needs to reach. Said plainly, since a
policy that scopes some rules while reading as if it scopes all of them is worse than one that
says which rule still admits any destination: **DNS and OpenBao are now scoped by destination as
well as by port below; Meta is scoped by port only, and stays that way.**

- DNS, UDP and TCP port 53, scoped by `feed.networkPolicy.dns.namespaceSelector` and
  `.podSelector`. Both default to kube-dns's own conventional namespace and pod label
  (`kube-system` / `k8s-app: kube-dns`), which CoreDNS also carries on most clusters for
  compatibility, kubeadm's default install included. **If your cluster's DNS pods do not carry
  these labels, the feed pod cannot resolve any name at all, Meta's included, which looks
  identical to a Meta outage from the outside rather than a policy error.** A `NetworkPolicy`
  peer's `podSelector` matches pods, not the `Service` in front of them, and the two can
  disagree, so verify the actual DNS pod labels, for example with
  `kubectl get pods -n kube-system -l k8s-app=kube-dns --show-labels`, before relying on the
  default. NodeLocal DNSCache is a second way this default misses: on a cluster running it, the
  pod's resolver points at a per-node pod labelled `k8s-app: node-local-dns`, not `kube-dns`,
  and whether that traffic is admitted then rests on the "traffic to and from the node is always
  allowed" exception this chart already relies on for kubelet probes, see above.

  Helm merges a user's override into the default map key by key, not key for key: an override
  under a key the default does not already use is added alongside the default, not instead of
  it. Setting `feed.networkPolicy.dns.podSelector` to `{app: coredns}` on a cluster whose CoreDNS
  pods carry `app: coredns` instead of `k8s-app: kube-dns` therefore renders both keys, a
  selector that matches no pod carrying only one of the two, and DNS stays blocked. Null the
  specific default key you mean to replace to drop it instead:

  ```yaml
  feed:
    networkPolicy:
      dns:
        podSelector:
          k8s-app: null
          app: coredns
  ```

  The same applies to `namespaceSelector`: overriding it under a key other than
  `kubernetes.io/metadata.name`, for example to also require a second label the namespace
  carries, adds that key alongside the default rather than replacing it, and DNS stays blocked
  the same way. Null the default key explicitly to replace it there too:

  ```yaml
  feed:
    networkPolicy:
      dns:
        namespaceSelector:
          kubernetes.io/metadata.name: null
          team: platform
  ```

  Set both selectors to `null` entirely (not `{}`: Helm merges a map default with an empty
  override instead of clearing it, so `{}` here would silently keep the default) to fall back to
  the port-only rule this chart shipped before, with no destination scoping at all.
- OpenBao, on `feed.networkPolicy.openBaoPort` (default `8200`, OpenBao's conventional API port)
  and `feed.networkPolicy.openBao.namespaceSelector`/`.podSelector`. The port is kept as its own
  explicit value rather than parsed out of `feed.config.openBaoAddr`'s URL, because Helm's
  templating has no clean way to read a URL's port; the destination scope is kept explicit for a
  related but distinct reason: `feed.config.openBaoAddr` may name an OpenBao installation outside
  this cluster entirely, which no namespace or pod selector could ever describe, so deriving one
  from that URL would only replace one guess with another. The default namespace selector matches
  this organisation's own namespace-per-topic convention (see `kubernetes-conventions`): OpenBao's
  own namespace is named `openbao`. No default pod selector: namespace scoping alone is already a
  significant tightening over the previous, fully open rule, and OpenBao deployments vary too much
  in their own pod labels for one default to fit everywhere. Keep the port in sync by hand with
  whatever port `feed.config.openBaoAddr` actually names, if it ever differs from the default. The
  same per-key merge as DNS above applies to `namespaceSelector`: an override under a key other
  than `kubernetes.io/metadata.name` is added alongside that default key, not instead of it, so
  null that key explicitly to replace it; set `namespaceSelector` to `null` entirely for the same
  port-only fallback as DNS above, for the same reason.

  `podSelector` has no default key today, so an override such as `{app: openbao}` becomes the
  whole selector with nothing in place to collide with. The same per-key merge trap as
  `namespaceSelector` above and `dns.podSelector` applies the moment a default key is ever added
  here: that default's own key would need the same explicit null in any override meant to
  replace it, not `{}`.
- Meta's Graph API, TCP port 443. **Left open, not merely unscoped by omission**: Meta serves this
  from a CDN with no fixed, documentable IP range, so there is no destination this rule could name
  that would not go stale. Of the three egress rules, this is the one that still admits any
  destination on its port.

## Values

See `values.yaml` for the full, commented list. The ones most deployments touch:

| Key | Description | Default |
| --- | --- | --- |
| `image.repository` | The API's container image (breaking: was the single website image) | `ghcr.io/ostendorf-cloud/ostendorf-tech-api` |
| `image.tag` | The API's image tag | `.Chart.AppVersion` |
| `operator.name`, `operator.street`, `operator.postalCode`, `operator.city`, `operator.email` | The operator the legal pages name. Required, no default; see "Operator" above | none |
| `operator.country`, `operator.phone`, `operator.vatId`, `operator.contentResponsible` | Optional operator facts the pages show. An empty value leaves its line out | none |
| `operator.representative`, `operator.register`, `operator.dataProtection` | Optional operator facts the frontend reads but no page shows | none |
| `replicaCount` | The API's pod replicas: 0 (stopped) or 1, never above (see "Replicas" above) | `1` |
| `service.port` | The API's Service and container port, routed for `/api` | `8080` |
| `service.metricsPort` | The API's metrics listener: health, readiness and metrics, on its own ClusterIP Service (breaking: was `service.adminPort`) | `8081` |
| `metrics.serviceMonitor.enabled` | Create a `ServiceMonitor` for the API and one for the frontend; needs the Prometheus Operator CRD; see "Health, readiness and metrics" above | `false` |
| `metrics.serviceMonitor.interval` | Scrape interval of both endpoints, for example `30s`. Empty leaves it to the Prometheus | `""` |
| `metrics.serviceMonitor.labels` | Extra labels on both `ServiceMonitor` objects | `{}` |
| `networkPolicy.enabled` | Create the API's `NetworkPolicy`; required while `ingress.enabled` or `httpRoute.enabled` is true; see "NetworkPolicy" above | `false` |
| `networkPolicy.ingressController.namespaceSelector` / `.podSelector` | Who may reach the API's http port. Namespace required when enabled | `{}` |
| `networkPolicy.scraper.from` | Who may reach the API's metrics port: a raw peer list, never empty | every pod of the namespace `monitoring` |
| `networkPolicy.dns.namespaceSelector` / `.podSelector` | Destination scope for the DNS egress rule | `kube-system` / `k8s-app: kube-dns` |
| `networkPolicy.smtp.cidr` | CIDR of the SMTP server. Required when enabled and `config.smtpHost` is set | `""` |
| `frontend.replicaCount` | The frontend's pod replicas, stateless, more than 1 allowed | `1` |
| `frontend.image.repository` | The frontend's container image | `ghcr.io/ostendorf-cloud/ostendorf-tech-frontend` |
| `frontend.image.tag` | The frontend's image tag | `.Chart.AppVersion` |
| `frontend.service.port` | The frontend's Service and container port, routed for `/` | `8080` |
| `frontend.service.metricsPort` | The frontend's metrics listener, on its own ClusterIP Service (breaking: was `frontend.service.adminPort`) | `8081` |
| `frontend.resources` | The frontend's resource requests and limits | see `values.yaml` |
| `frontend.goMemLimit` | `GOMEMLIMIT` of the frontend, below `frontend.resources.limits.memory`; empty renders none | `86MiB` |
| `frontend.networkPolicy.enabled` | Create the frontend's `NetworkPolicy`; required while `ingress.enabled` or `httpRoute.enabled` is true; see "NetworkPolicy" above | `false` |
| `frontend.networkPolicy.ingressController.namespaceSelector` / `.podSelector` | Who may reach the frontend's http port. Namespace required when enabled | `{}` |
| `frontend.networkPolicy.scraper.from` | Who may reach the frontend's metrics port: a raw peer list, never empty | every pod of the namespace `monitoring` |
| `frontend.networkPolicy.dns.namespaceSelector` / `.podSelector` | Destination scope for the DNS egress rule | `kube-system` / `k8s-app: kube-dns` |
| `frontend.networkPolicy.umami.cidr` / `.namespaceSelector` / `.podSelector` | Egress to Umami. One is required when enabled and `config.umamiUrl` is set | `""` / `{}` / `{}` |
| `frontend.networkPolicy.umami.port` | Port of Umami egress | `443` |
| `ingress.hosts` | Hosts of the `Ingress`, each with the fixed `/api` and `/` routes (breaking: `paths` is gone) | `[{host: ostendorf.tech}]` |
| `ingress.enabled` | Create an `Ingress`. Requires `config.trustedProxies` and both NetworkPolicies; see those rows. Mutually exclusive with `httpRoute.enabled`; see "External routing" above. | `false` |
| `ingress.annotations` | Annotations for the `Ingress` | `{}` |
| `ingress.tls` | TLS configuration for the `Ingress` | `[]` |
| `httpRoute.enabled` | Create a Gateway API `HTTPRoute`. Requires `config.trustedProxies` and both NetworkPolicies; see those rows. Mutually exclusive with `ingress.enabled`; see "External routing" above. | `false` |
| `httpRoute.hostnames` | Hostnames the `HTTPRoute` matches | `[]` |
| `httpRoute.annotations` | Annotations for the `HTTPRoute` | `{}` |
| `httpRoute.parentRefs.name` | Name of the `Gateway` to attach to. Required when `httpRoute.enabled` is true | `""` |
| `httpRoute.parentRefs.namespace` | Namespace the `Gateway` lives in. Required when `httpRoute.enabled` is true; see "External routing" above for why this has no same-namespace fallback | `""` |
| `httpRoute.parentRefs.sectionName` | Specific listener on the `Gateway` to attach to, when it exposes more than one | `""` |
| `resources` | Pod resource requests/limits | see `values.yaml` |
| `goMemLimit` | `GOMEMLIMIT` of the API, below `resources.limits.memory`; empty renders none, see "Posts and memory" | `172MiB` |
| `config.siteUrl` | The site's own canonical origin | `https://ostendorf.tech` |
| `config.listenAddr` | Address the public listener binds (`LISTEN_ADDR`); must match `service.port` | `:8080` |
| `config.logLevel` | `debug`, `info`, `warn` or `error` (`LOG_LEVEL`) | `info` |
| `config.allowPlainHttp` | Turns HSTS off, for a plain `http` development run. Refused at render time while `config.siteUrl` is `https` | `false` |
| `config.rateLimitBurst` / `config.rateLimitPer` | Requests one client address may make before waiting, and the burst's refill period | `120` / `1m` |
| `config.challengeRateLimitBurst` / `config.challengeRateLimitPer` | Same, for `GET /api/v1/contact/challenge` | `10` / `20s` |
| `config.contactRateLimitBurst` / `config.contactRateLimitPer` | Same, for `POST /api/v1/contact` | `5` / `10m` |
| `config.mailRateLimitBurst` / `config.mailRateLimitPer` | Contact mails sent in total, across every client address, and the refill period | `50` / `1h` |
| `config.contactTo` | Required. Recipient address of every contact mail. An empty value fails the render | none |
| `config.contactFrom` | Envelope sender address of every contact mail | `ostendorf.tech <no-reply@ostendorf.cloud>` |
| `config.smtpHost` | SMTP submission server, a bare host name (`SMTP_HOST`). Empty leaves the contact form unconfigured (503) | `""` |
| `config.smtpPort` | Its port (`SMTP_PORT`): 587 requires STARTTLS, 465 means TLS from the first byte | `587` |
| `config.metricsListenAddr` | The metrics listener address, rendered into govue's `ADMIN_ADDR`; must match `service.metricsPort` (breaking: was `config.adminListenAddr`) | `:8081` |
| `config.trustedProxies` | Addresses or CIDRs of the ingress controller or Gateway pods, not the whole pod range, for client IP resolution. Required when `ingress.enabled` or `httpRoute.enabled` is true. A range with the prefix length 0 is refused (see the note under "Installing" above) | `""` |
| `config.feedRefreshInterval` | How often the website asks the feed service for the current post list | `5m` |
| `config.umamiUrl` | `UMAMI_URL` of the frontend: base URL of the Umami that page views are reported to, empty counts nothing. Not a secret. Plain `http` only for localhost or a name inside the cluster. Needs `config.trustedProxies` behind an Ingress or Gateway, or nothing is counted | `""` |
| `config.umamiWebsiteId` | `UMAMI_WEBSITE_ID`: UUID of the website in Umami, set together with `config.umamiUrl`, one alone stops the start. Not a secret | `""` |
| `config.umamiTimeout` / `config.umamiQueueSize` | Optional `UMAMI_TIMEOUT` (a Go duration) and `UMAMI_QUEUE_SIZE`, frontend only. Empty or `0` leaves govue's default | `""` / `0` |
| `existingSecret.name` | Name of the existing `Secret` | `""` (required) |
| `feed.enabled` | Create the feed service's `Deployment`, `Service`, `ServiceAccount` and `NetworkPolicy`; see "Feed service" above | `false` |
| `feed.image.repository` | Feed service container image, published by the `image-build` matrix; see "Feed service" above | `ghcr.io/ostendorf-cloud/ostendorf-tech-feed` |
| `feed.service.port` | Feed service's public container and Service port, the posts API | `8080` |
| `feed.service.metricsPort` | Feed service's metrics listener: health, readiness and metrics, on its own ClusterIP Service (breaking: was `feed.service.adminPort`) | `8081` |
| `feed.networkPolicy.scraper.from` | Who may reach the feed's metrics port: a raw peer list, never empty | every pod of the namespace `monitoring` |
| `feed.config.openBaoAddr` | OpenBao address the feed service authenticates against. Required when `feed.enabled` is true; see "Feed service" above | `""` (required) |
| `feed.config.openBaoAuthMethod` | How the feed service logs in to OpenBao: `kubernetes` for a cluster, `token` for tests; see "Feed service" above | `kubernetes` |
| `feed.config.openBaoRole` | OpenBao Kubernetes auth role the feed service logs in as. Required with the `kubernetes` method, refused with `token`; see "Feed service" above | `""` (required) |
| `feed.openBaoToken.existingSecret` | Name of an existing Secret holding the OpenBao token. Required with the `token` method, refused with `kubernetes`. There is no value for the token itself | `""` |
| `feed.openBaoToken.existingSecretKey` | Key of the OpenBao token inside that Secret | `token` |
| `feed.config.listenAddr` | Address the feed service binds (`LISTEN_ADDR`); must match `feed.service.port` | `:8080` |
| `feed.config.metricsListenAddr` | Address of the feed service's metrics listener, rendered into `ADMIN_ADDR` (breaking: was `feed.config.adminListenAddr`); must match `feed.service.metricsPort` and differ from `feed.config.listenAddr` | `:8081` |
| `feed.config.logLevel` | `debug`, `info`, `warn` or `error` | `info` |
| `feed.config.openBaoAuthPath` | Mount path of OpenBao's Kubernetes auth method | `kubernetes` |
| `feed.config.openBaoJwtFile` | Path the projected service account token is mounted at | `/var/run/secrets/openbao/token` |
| `feed.config.openBaoSecretPath` | OpenBao KV v2 data path of the secret holding the Instagram access token; the policy in "Feed service" grants access to it | `instagram.com/api-tokens/data/simonostendorf.vtech` |
| `feed.config.openBaoSecretKeyAccessToken` | Key of the Instagram access token inside that secret. Not empty, no `/`, no control character | `access_token` |
| `feed.config.openBaoSecretKeyRefreshedAt` | Key of the RFC 3339 refresh time inside that secret. Same rules | `refreshed_at` |
| `feed.config.syncInterval` | How often the feed is reloaded from Meta, `1m` to `24h` | `1h` |
| `feed.config.tokenRefreshAge` | Token age after which a refresh is tried, `24h` to `50d` | `7d` |
| `feed.config.apiVersion` | Graph API version calls are made against | `v23.0` |
| `feed.config.postCount` | Caps the number of posts one sync collects, `0` means the maximum of `10000`; each costs its picture in memory, see "Posts and memory" | `200` |
| `feed.config.postsPerRequest` | Posts one request to Meta asks for, `1` to `100` | `50` |
| `feed.goMemLimit` | `GOMEMLIMIT` of the feed service, below `feed.resources.limits.memory`; empty renders none, see "Posts and memory" | `144MiB` |
| `feed.serviceAccountToken.audience` | Audience of the projected token. Empty uses the API server's default | `""` |
| `feed.serviceAccountToken.expirationSeconds` | Lifetime of the projected token | `3600` |
| `feed.networkPolicy.enabled` | Create a `NetworkPolicy` restricting the feed service's traffic, once `feed.enabled` is also true; see "NetworkPolicy" above | `true` |
| `feed.networkPolicy.openBaoPort` | Port OpenBao egress is allowed on; keep in sync with `feed.config.openBaoAddr` | `8200` |
| `feed.networkPolicy.dns.namespaceSelector` / `.podSelector` | Destination scope for the DNS egress rule; see "NetworkPolicy" above | `kube-system` / `k8s-app: kube-dns` |
| `feed.networkPolicy.openBao.namespaceSelector` / `.podSelector` | Destination scope for the OpenBao egress rule; see "NetworkPolicy" above | `openbao` / none |

## Uninstalling

```sh
helm uninstall ostendorf-tech
```

Removes the frontend's and the API's `Deployment`, `Service` and `ServiceAccount`, their
`NetworkPolicy` objects if enabled, their `ServiceMonitor` objects if enabled, and the
`Ingress` or `HTTPRoute`, whichever was enabled;
the feed service's own `Deployment`, `Service`,
`ServiceAccount` and `NetworkPolicy`, if `feed.enabled` was set, are removed the same way.
Neither OpenBao nor anything stored in it is touched: this chart never created it, so it is never
removed by it either, the same reasoning as the existing `Secret` `existingSecret.name` points
at.

## Verification

This chart is verified with:

- `helm lint`, over the default values and the documented ingress-enabled, httpRoute-enabled and
  feed-enabled combinations. `helm lint` never propagates a template's `fail` or `required` call;
  it logs either at INFO and still exits zero, so it covers a values mistake schema validation
  would catch, not one of this chart's own render-time guards.
- `helm template`, for the same combinations as `helm lint` above, and for a must-fail set: one
  combination per render-time guard in `templates/deployment.yaml` (the API's),
  `templates/deployment-frontend.yaml`, `templates/deployment-feed.yaml`,
  `templates/httproute.yaml` and the NetworkPolicy templates, each asserted to fail with that
  guard's own message rather than merely to render. `helm lint` cannot stand in for this: see
  the bullet above.
- `kubeconform`, against the rendered manifests of the must-succeed combinations. The default
  schema set carries no Gateway API schemas, so an httpRoute-enabled render's `HTTPRoute` is
  validated with a second `-schema-location` added after the default one, pointing at the
  community [CRDs-catalog](https://github.com/datreeio/CRDs-catalog):

  ```sh
  kubeconform -strict -summary \
    -schema-location default \
    -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
  ```

- [`helm-unittest`](https://github.com/helm-unittest/helm-unittest), run with
  `helm unittest charts/ostendorf.tech`; see `mise.toml` for how the plugin is pinned. Its
  `failedTemplate` suites cover the same render-time guards as the must-fail set above,
  independently: both have to agree before a guard counts as checked.

`scripts/validate-chart.sh` holds the must-succeed and must-fail `--set` combinations in one
place, shared by `task lint:helm` (`helm lint` over the must-succeed set, then `helm template`
over the must-fail set) and `task validate:kubeconform` (`helm template` piped into `kubeconform`
over the must-succeed set), so CI and a local run check the exact same combinations.
`task test:helm` runs `helm-unittest` separately. Each has its own job in CI. All three first
run `task helm:deps`, which fetches the `ostendorf-netpol` dependency and needs network access
to ghcr. A live end-to-end
install into a real cluster is a separate, tracked follow-up, not part of this chart's static
verification.
