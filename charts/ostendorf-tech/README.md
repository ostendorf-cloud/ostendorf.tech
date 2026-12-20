# ostendorf-tech chart

The website of Simon Ostendorf Veranstaltungstechnik. For now the chart holds the Instagram feed service.

The chart holds one component for now: the feed, which keeps the latest Instagram posts and their pictures in memory and serves them to the API. The API and the frontend come into the chart when their images exist. Until then the chart creates no Ingress and no HTTPRoute, because the feed is internal: only the pods of the component `api` of the same release may reach its posts port.

```sh
helm install ostendorf-tech oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech \
  --version <version> \
  --namespace ostendorf-tech --create-namespace \
  --set feed.openBaoAddr=https://openbao.openbao.svc:8200 \
  --set feed.openBaoRole=ostendorf-tech-feed
```

## What the feed needs in OpenBao

The feed logs in with the token of its service account, `<fullname>-feed`. The fullname is the release name followed by `ostendorf-tech`, or the release name alone when it already contains `ostendorf-tech`, so the install above gives `ostendorf-tech-feed`. `NOTES.txt` prints the real name after the install. Create these in OpenBao before the install, in the infrastructure code that owns OpenBao:

- A Kubernetes login at the mount `feed.openBaoAuthPath` that trusts the cluster.
- A role `feed.openBaoRole` bound to that service account and the namespace of the release.
- A policy on the role with `read` on `feed.openBaoSecretPath`, and `create` and `update` on the same path for the refresh of the token. The default path is `instagram.com/api-tokens/data/simonostendorf.vtech`, the data path of a KV v2 mount.

```hcl
path "instagram.com/api-tokens/data/simonostendorf.vtech" {
  capabilities = ["read", "create", "update"]
}
```

The secret holds the keys `access_token` and `refreshed_at`. The feed stays unready until its first successful sync with Meta.

## Memory

The feed keeps every picture in memory. With the default 200 posts, set `feed.resources.limits.memory` to `256Mi` and leave `feed.goMemLimit` at `230MiB`. For more posts raise both, and keep `goMemLimit` at about 90 % of the limit.

## Network

With `feed.networkPolicyEnabled`, which is the default, the feed accepts the posts port 8080 only from pods that carry the selector labels of the component `api` of the same release in the same namespace. The admin port 8081 with health, readiness and metrics accepts only `feed.networkPolicyScraperFrom`. The feed may send DNS to `feed.networkPolicyDns`, reach OpenBao at `feed.networkPolicyOpenBao` on `feed.openBaoPort`, and reach any destination on port 443 for Meta. The rule for Meta is scoped by port only, because Meta publishes no fixed range of addresses.

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| feed.affinity | object | `{}` | Affinity. |
| feed.apiVersion | string | `"v23.0"` | Version of Meta's Graph API. |
| feed.extraEnv | object | `{}` | Extra environment variables as a map of name to value. A name that the chart sets itself fails the install. |
| feed.goMemLimit | string | `"230MiB"` | Memory limit of the Go runtime, written as `GOMEMLIMIT`, for example `230MiB`. Keep it at about 90 % of `resources.limits.memory`, so the runtime collects garbage before the kernel ends the pod, and raise it with `postCount`: every post costs the bytes of its picture. The default fits a limit of `256Mi` and the default 200 posts. Empty sets no variable. |
| feed.hardeningEnabled | bool | `true` | Container hardening: user 65532 that is not root, read-only root file system, no capabilities, no privilege escalation and seccomp `RuntimeDefault`. Turn it off only when your platform needs other settings, for example a user that it assigns. With it off the chart sets no security context of its own and `podSecurityContext` and `securityContext` apply. With it on they must be empty, and the schema rejects any other value. |
| feed.imageDigest | string | `""` | Image digest, for example `sha256:...`. It wins over the tag. |
| feed.imagePullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| feed.imageRepository | string | `"ghcr.io/ostendorf-cloud/ostendorf-tech-feed"` | Image repository. |
| feed.imageTag | string | `""` | Image tag. Empty means the `appVersion` of the chart. |
| feed.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error`. |
| feed.networkPolicyDns | list | `[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"kube-system"}},"podSelector":{"matchLabels":{"k8s-app":"kube-dns"}}}]` | Destinations of the DNS rule on port 53, as a list of NetworkPolicy peers. Empty allows any destination on that port. The default is the DNS pods of `kube-system`. |
| feed.networkPolicyEnabled | bool | `true` | Create a NetworkPolicy for the feed. It admits the API on the posts port, the scraper on the admin port, and allows DNS, OpenBao and Meta. |
| feed.networkPolicyOpenBao | list | `[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"openbao"}}}]` | Destinations of the OpenBao rule, as a list of NetworkPolicy peers. Empty allows any destination on `openBaoPort`. The default is every pod of the namespace `openbao`. |
| feed.networkPolicyScraperFrom | list | `[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"monitoring"}}}]` | Sources that may reach the admin port, as a list of NetworkPolicy peers. It must not be empty while the policy is on. The default is every pod of the namespace `monitoring`. |
| feed.nodeSelector | object | `{}` | Node selector. |
| feed.openBaoAddr | string | `""` | Address of OpenBao, for example `https://openbao.openbao.svc:8200`. Required. |
| feed.openBaoAuthPath | string | `"kubernetes"` | Mount of the Kubernetes login in OpenBao. |
| feed.openBaoPort | int | `8200` | Port of OpenBao for the egress rule. Keep it equal to the port in `openBaoAddr`. |
| feed.openBaoRole | string | `""` | Role of the Kubernetes login. It must be bound to the service account of the feed. Required. |
| feed.openBaoSecretKeyAccessToken | string | `"access_token"` | Key of the access token inside the secret. |
| feed.openBaoSecretKeyRefreshedAt | string | `"refreshed_at"` | Key of the refresh time inside the secret. |
| feed.openBaoSecretPath | string | `"instagram.com/api-tokens/data/simonostendorf.vtech"` | KV v2 data path of the secret with the Instagram token. |
| feed.podAnnotations | object | `{}` | Annotations of the pod. |
| feed.podLabels | object | `{}` | Labels of the pod. |
| feed.podSecurityContext | object | `{}` | Security context of the pod. It applies only when `hardeningEnabled` is `false`. |
| feed.postCount | int | `200` | Most posts that the feed keeps, `0` for the maximum of 10000. Scale `goMemLimit` with it. |
| feed.postsPerRequest | int | `50` | Posts per call to Meta, 1 to 100. |
| feed.readinessProbePath | string | `"/readyz"` | Path of the readiness probe on the admin port. `/readyz` is ready only after a successful sync with Meta. Change it only for a test that has no valid token. |
| feed.resources | object | `{}` | Resources of the container. Empty means none are set. For example `{requests: {cpu: 10m, memory: 128Mi}, limits: {memory: 256Mi}}`, which fits the default of 200 posts. |
| feed.securityContext | object | `{}` | Security context of the container. It applies only when `hardeningEnabled` is `false`. |
| feed.syncInterval | string | `"1h"` | How often the posts are loaded again, 1 minute to 24 hours, for example `1h`. |
| feed.tokenRefreshAge | string | `"7d"` | Age at which the access token is refreshed, 1 to 50 days, for example `7d`. |
| feed.tolerations | list | `[]` | Tolerations. |
| fullnameOverride | string | `""` | Override of the base name of the resources. |
| imagePullSecrets | list | `[]` | Secrets for pulling the images, as a list of `{name: secret}`. |
| nameOverride | string | `""` | Override of the chart name. |
| testImage.digest | string | `"sha256:7e4453d5b75226300a567e6b7b865d8c0da503d1550bbf5cd57849d69c8d9d4c"` | Digest of the test image. The default pins the tag. Renovate keeps all three values current. |
| testImage.repository | string | `"curlimages/curl"` | Repository of the image of `helm test`, a small image with `curl`. The test pod requests the Service of the feed with it. |
| testImage.tag | string | `"8.24.0"` | Tag of the test image. |
