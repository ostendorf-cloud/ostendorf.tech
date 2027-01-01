# ostendorf-tech chart

The website of Simon Ostendorf Veranstaltungstechnik. For now the chart holds the Instagram feed service.

The chart holds three components, each with its own Deployment, Service, service account and NetworkPolicy:

- `feed` keeps the latest Instagram posts and their pictures in memory and serves them to the API. It is internal: only the pods of the component `api` of the same release may reach its posts port.
- `api` serves the posts, the contact form and the facts of the operator under `/v1/...`.
- `frontend` serves the prerendered site on `static-server`, on port 3000.

The chart creates no Ingress and no HTTPRoute until you turn them on.

```sh
helm install ostendorf-tech oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech \
  --version <version> \
  --namespace ostendorf-tech --create-namespace \
  --set feed.openBaoAddr=https://openbao.openbao.svc:8200 \
  --set feed.openBaoRole=ostendorf-tech-feed \
  --set api.contactTo=inbox@example.org \
  --set operator.name="Example Operator" \
  --set operator.street="Example Street 1" \
  --set-string operator.postalCode=00000 \
  --set operator.city="Example City" \
  --set operator.email=operator@example.org \
  --set imprintUrl=https://example.org/imprint/ \
  --set privacyUrl=https://example.org/privacy/ \
  --set 'api.networkPolicyIngressFrom[0].namespaceSelector.matchLabels.kubernetes\.io/metadata\.name=ingress' \
  --set 'frontend.networkPolicyIngressFrom[0].namespaceSelector.matchLabels.kubernetes\.io/metadata\.name=ingress'
```

The values `feed.openBaoAddr`, `feed.openBaoRole`, `api.contactTo`, `operator.name`, `operator.city` and `operator.email` have no default, and the install fails without them. So do `api.networkPolicyIngressFrom` and `frontend.networkPolicyIngressFrom` while their policies are on. They name the pods that may reach the two components, usually the ingress controller.

## Imprint and privacy page

The frontend has an imprint at `https://<host>/imprint/` and a privacy page at `https://<host>/privacy/`. Both addresses send the visitor to the German or the English page. The footer links the addresses in `imprintUrl` and `privacyUrl`, so set them to these two, or to pages of your own. The legal texts of this chart's images are all rights reserved and describe the site of their author. For a site of your own, link your own pages.

The two pages show their text only when `operator.name`, `operator.street`, `operator.postalCode`, `operator.city` and `operator.email` are set. Each value of `operator` is plain ASCII text of at most 200 characters, so write `ae`, `oe`, `ue` and `ss` for umlauts and `und` for `&`. The API reads `name`, `city`, `email` and `phone` from the same values, so the rule holds for the footer and the terms too.

The privacy page shows the blocks that are true for your deployment:

| Value | Turn it on when |
| --- | --- |
| `privacySelfHosting` | The site runs on your own hardware in Germany. |
| `privacyHetznerHosting` | The site runs on a server you rent in the European Union. It wins over `privacySelfHosting`. |
| `privacyCloudflare` | Cloudflare proxies the requests and connects to your server with TLS. Leave it off when Cloudflare only answers DNS queries. |
| `privacyHetznerMail` | You run your mail server on a server rented from Hetzner. |

For any other hosting, leave both hosting values off. No block describes it.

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

The secret holds the keys `access_token` and `refreshed_at`. The feed stays unready until its first successful sync with Meta. Until then it retries the sync every 1 to 30 seconds and logs the reason of each failed try.

## Routes

The API serves `/v1/...`. It has a host of its own or shares the host of the site. `api.trustedProxies` is the range of your ingress controller in both cases. Without it every visitor shares one address in the rate limit of the contact form.

### The API on its own host

Set `frontend.ingressHost` to the host of the site, `api.siteUrl` to its address and `api.publicHost` to the host of the API, for example `api.example.org`. The Ingress or the HTTPRoute of the API then serves that host at `/`, and the browser calls `https://api.example.org/v1/...`.

- The API allows the origin of `api.siteUrl` with CORS, and no other one.
- The `Content-Security-Policy` of the pages names the API host in `connect-src` and `img-src`.
- The API host needs https. For an Ingress, name its certificate in `api.ingressTlsSecret` and set no rewrite annotation. For an HTTPRoute, a listener in `httpRouteParentRefs` must accept the host.
- Use a host below the same domain as the site. A browser refuses the pictures of the posts from any other one, because the API sends `Cross-Origin-Resource-Policy: same-site`.

### The API on the host of the site

Leave `api.publicHost` empty and set `frontend.ingressHost` and `api.ingressHost` to the same host. The frontend serves `/` and the API serves `/api`, because the browser calls `/api/v1/...` on the origin of the site. The prefix `/api` must be removed on the way.

- With `httpRouteEnabled`, the HTTPRoute of the API carries a `URLRewrite` filter that replaces the prefix `/api` with `/`. Set `httpRouteParentRefs` to your Gateway. The chart creates no Gateway.
- With `ingressEnabled`, an Ingress has no portable rewrite. Set the rewrite annotation of your controller in `api.ingressAnnotations`, for example `nginx.ingress.kubernetes.io/rewrite-target: /$2` with the path `/api(/|$)(.*)`.

A component without a host gets no route.

## Mail

The contact form is off while `api.smtpHost` is empty, and the API still starts. For mail, set `api.smtpHost` and `api.smtpPort`, and create a Secret with the user name and the password in the namespace of the release. Name it in `api.smtpExistingSecret`, and name its keys in `api.smtpSecretKeyUsername` and `api.smtpSecretKeyPassword`. The chart mounts the Secret read-only and gives the API the paths of the two files. It never creates the Secret and never puts the password into an environment variable or a manifest.

`api.smtpPlain` sends mail without TLS, for a mail catcher. The schema rejects it together with `api.smtpExistingSecret` or port 465.

## One replica of the API

The API runs as one replica with the strategy `Recreate`, and the chart has no value for the number of replicas. Its rate limits, the ceiling of 50 mails per hour and the record of used proofs of work live in memory, and it draws the key of the proofs at start. A second replica would double every limit, and an update that starts the new pod before it stops the old one would run two at once.

## Memory

The feed keeps every picture in memory. With the default 200 posts, set `feed.resources.limits.memory` to `256Mi` and leave `feed.goMemLimit` at `230MiB`. For more posts raise both, and keep `goMemLimit` at about 90 % of the limit.

## Network

With `feed.networkPolicyEnabled`, which is the default, the feed accepts the posts port 8080 only from pods that carry the selector labels of the component `api` of the same release in the same namespace. The admin port 8081 with health, readiness and metrics accepts only `feed.networkPolicyScraperFrom`. The feed may send DNS to `feed.networkPolicyDns`, reach OpenBao at `feed.networkPolicyOpenBao` on `feed.openBaoPort`, and reach any destination on port 443 for Meta. The rule for Meta is scoped by port only, because Meta publishes no fixed range of addresses.

The API accepts its public port 8080 from `api.networkPolicyIngressFrom` and from the test pods of the release, and its admin port 8081 only from `api.networkPolicyScraperFrom`. It may send DNS to `api.networkPolicyDns`, reach the feed of the release on port 8080, and, when `api.smtpHost` is set, reach `api.networkPolicySmtp` on `api.smtpPort`. Empty `api.networkPolicySmtp` allows any destination on that port.

The frontend accepts port 3000 from `frontend.networkPolicyIngressFrom` and from the test pods, and may send nothing.

`helm test` runs one pod for each component. The pods carry the label `app.kubernetes.io/component: test`, which the policies of the API and the frontend admit.

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| api.affinity | object | `{}` | Affinity. |
| api.contactFrom | string | `""` | Sender of the mail, with or without a name. Empty means the default of the API. |
| api.contactRateLimitBurst | int | `5` | Mails that one client address may send in a burst. |
| api.contactRateLimitPer | string | `"10m"` | Time in which the burst of one client address refills, for example `10m`. |
| api.contactTo | string | `""` | Address that receives the mail of the contact form. Required. |
| api.extraEnv | object | `{}` | Extra environment variables as a map of name to value. A name that the chart sets itself fails the install. |
| api.feedUrl | string | `""` | Address of the feed, for example `http://feed:8080`. Empty means the Service of the feed of this release. |
| api.hardeningEnabled | bool | `true` | Container hardening: user 65532 that is not root, read-only root file system, no capabilities, no privilege escalation and seccomp `RuntimeDefault`. Turn it off only when your platform needs other settings, for example a user that it assigns. With it off the chart sets no security context of its own and `podSecurityContext` and `securityContext` apply. With it on they must be empty, and the schema rejects any other value. |
| api.imageDigest | string | `""` | Image digest, for example `sha256:...`. It wins over the tag. |
| api.imagePullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| api.imageRepository | string | `"ghcr.io/ostendorf-cloud/ostendorf-tech-api"` | Image repository. |
| api.imageTag | string | `""` | Image tag. Empty means the `appVersion` of the chart. |
| api.ingressAnnotations | object | `{}` | Extra annotations of the Ingress of the API. Set the rewrite annotation of your controller here: the API serves `/v1/...` and the path prefix `/api` must be removed. The HTTPRoute does it on its own. With `publicHost` there is no prefix, so set no rewrite. |
| api.ingressHost | string | `""` | Host of the Ingress and the HTTPRoute of the API while `publicHost` is empty. Empty means it has no route. |
| api.ingressPath | string | `"/api"` | Path prefix of the API on `ingressHost`. The API serves `/v1/...`, so the prefix must be removed before it reaches the API. |
| api.ingressTlsSecret | string | `""` | Name of the TLS Secret of the Ingress, a Secret of the type `kubernetes.io/tls`. Empty means no TLS section. |
| api.logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error`. |
| api.networkPolicyDns | list | `[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"kube-system"}},"podSelector":{"matchLabels":{"k8s-app":"kube-dns"}}}]` | Destinations of the DNS rule on port 53, as a list of NetworkPolicy peers. Empty allows any destination on that port. The default is the DNS pods of `kube-system`. |
| api.networkPolicyEnabled | bool | `true` | Create a NetworkPolicy for the API. It admits `networkPolicyIngressFrom` and the test pods of this release on the public port, the scraper on the admin port, and allows DNS, the feed and the mail server. |
| api.networkPolicyIngressFrom | list | `[]` | Sources that may reach the public port, as a list of NetworkPolicy peers, for example your ingress controller. It must not be empty while the policy is on, because a rule without a source would admit every pod. |
| api.networkPolicyScraperFrom | list | `[{"namespaceSelector":{"matchLabels":{"kubernetes.io/metadata.name":"monitoring"}}}]` | Sources that may reach the admin port, as a list of NetworkPolicy peers. It must not be empty while the policy is on. The default is every pod of the namespace `monitoring`. |
| api.networkPolicySmtp | list | `[]` | Destinations of the mail rule, as a list of NetworkPolicy peers. Empty allows any destination on `smtpPort`. The rule exists only when `smtpHost` is set. |
| api.nodeSelector | object | `{}` | Node selector. |
| api.podAnnotations | object | `{}` | Annotations of the pod. |
| api.podLabels | object | `{}` | Labels of the pod. |
| api.podSecurityContext | object | `{}` | Security context of the pod. It applies only when `hardeningEnabled` is `false`. |
| api.publicHost | string | `""` | Own host of the API, for example `api.example.org`. It must differ from the host of the site and be reached over https. The routes of the API then serve this host at `/`, without a prefix, and `ingressHost` and `ingressPath` do not apply. The pages call `https://<publicHost>/v1/...`. Empty means the API shares the host of the site. |
| api.resources | object | `{}` | Resources of the container. Empty means none are set. For example `{requests: {cpu: 10m, memory: 32Mi}, limits: {memory: 128Mi}}`. |
| api.securityContext | object | `{}` | Security context of the container. It applies only when `hardeningEnabled` is `false`. |
| api.siteUrl | string | `"https://ostendorf.tech"` | Public address of the site. Its host binds the proofs of work and its origin is the trusted origin of the contact form. |
| api.smtpExistingSecret | string | `""` | Name of an existing Secret with the user name and the password of the mail server. The chart mounts it read-only and never creates it. The API reads the values from files, so they appear in no environment and no render. |
| api.smtpHost | string | `""` | Host of the mail server. Empty turns the contact form off, and the API still starts. |
| api.smtpPlain | bool | `false` | Send mail without TLS, for a mail catcher. It cannot be combined with `smtpExistingSecret` or with port 465, and the schema rejects it. |
| api.smtpPort | int | `587` | Port of the mail server. Port 465 speaks TLS from the first byte, any other port uses STARTTLS. |
| api.smtpSecretKeyPassword | string | `"password"` | Key of the password in the Secret. |
| api.smtpSecretKeyUsername | string | `"username"` | Key of the user name in the Secret. |
| api.tolerations | list | `[]` | Tolerations. |
| api.trustedProxies | list | `[]` | Proxies whose `X-Forwarded-For` is believed, as a list of addresses or CIDR ranges. Set the range of your ingress controller, or every visitor shares one address in the rate limit. |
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
| frontend.affinity | object | `{}` | Affinity. |
| frontend.extraEnv | object | `{}` | Extra environment variables as a map of name to value. A name that the chart sets itself fails the install. |
| frontend.hardeningEnabled | bool | `true` | Container hardening: user 65532 that is not root, read-only root file system, no capabilities, no privilege escalation and seccomp `RuntimeDefault`. Turn it off only when your platform needs other settings, for example a user that it assigns. With it off the chart sets no security context of its own and `podSecurityContext` and `securityContext` apply. With it on they must be empty, and the schema rejects any other value. |
| frontend.imageDigest | string | `""` | Image digest, for example `sha256:...`. It wins over the tag. |
| frontend.imagePullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| frontend.imageRepository | string | `"ghcr.io/ostendorf-cloud/ostendorf-tech-frontend"` | Image repository. |
| frontend.imageTag | string | `""` | Image tag. Empty means the `appVersion` of the chart. |
| frontend.ingressAnnotations | object | `{}` | Extra annotations of the Ingress of the frontend. |
| frontend.ingressHost | string | `""` | Host of the Ingress and the HTTPRoute of the frontend. Empty means it has no route. |
| frontend.ingressPath | string | `"/"` | Path prefix of the frontend on its host. |
| frontend.ingressTlsSecret | string | `""` | Name of the TLS Secret of the Ingress, a Secret of the type `kubernetes.io/tls`. Empty means no TLS section. |
| frontend.networkPolicyEnabled | bool | `true` | Create a NetworkPolicy for the frontend. It admits `networkPolicyIngressFrom` and the test pods of this release on port 3000 and allows no egress. |
| frontend.networkPolicyIngressFrom | list | `[]` | Sources that may reach port 3000, as a list of NetworkPolicy peers, for example your ingress controller. It must not be empty while the policy is on, because a rule without a source would admit every pod. |
| frontend.nodeSelector | object | `{}` | Node selector. |
| frontend.podAnnotations | object | `{}` | Annotations of the pod. |
| frontend.podLabels | object | `{}` | Labels of the pod. |
| frontend.podSecurityContext | object | `{}` | Security context of the pod. It applies only when `hardeningEnabled` is `false`. |
| frontend.resources | object | `{}` | Resources of the container. Empty means none are set. For example `{requests: {cpu: 10m, memory: 16Mi}, limits: {memory: 64Mi}}`. |
| frontend.securityContext | object | `{}` | Security context of the container. It applies only when `hardeningEnabled` is `false`. |
| frontend.tolerations | list | `[]` | Tolerations. |
| fullnameOverride | string | `""` | Override of the base name of the resources. |
| httpRouteEnabled | bool | `false` | Create an HTTPRoute of the Gateway API for every component that has an `ingressHost`. The chart creates no Gateway. |
| httpRouteParentRefs | list | `[]` | Parent references of the HTTPRoutes, as a list of `{name, namespace, sectionName}`. |
| imagePullSecrets | list | `[]` | Secrets for pulling the images, as a list of `{name: secret}`. |
| imprintUrl | string | `""` | Address of the imprint, for example `https://<host>/imprint/` for the page of this site. The footer links it. Empty means no link. |
| ingressAnnotations | object | `{}` | Annotations of every Ingress. They are merged with the annotations of the component, which win. |
| ingressClassName | string | `""` | Ingress class name. Empty means the default class of the cluster. |
| ingressEnabled | bool | `false` | Create an Ingress for every component that has an `ingressHost`. |
| nameOverride | string | `""` | Override of the chart name. |
| operator.city | string | `""` | City. Required. |
| operator.contentResponsible | string | `""` | Person responsible for the content in the sense of Section 18(2) MStV, when it is not the operator. Optional: an empty value removes the line. |
| operator.country | string | `""` | Country. Optional: an empty value removes the line. |
| operator.dataProtection | string | `""` | Contact for questions about data protection, shown in the privacy policy. Optional: an empty value removes the line. |
| operator.email | string | `""` | Email address. Required: the API shows it, and the imprint links it. |
| operator.name | string | `""` | Name of the operator. Required: the API shows it, and so do the footer and the terms. |
| operator.phone | string | `""` | Phone number. In international form (+49 ...) it gives the phone and WhatsApp links of the contact section and the footer. Optional: an empty value removes them and the line. |
| operator.postalCode | string | `""` | Postal code. Needed for the legal pages to show their text. |
| operator.register | string | `""` | Register entry. Optional: an empty value removes the section. |
| operator.representative | string | `""` | Representative. Optional: an empty value removes the line. |
| operator.street | string | `""` | Street and number. Needed for the legal pages to show their text. |
| operator.vatId | string | `""` | VAT identification number. Optional: an empty value removes the section. |
| privacyCloudflare | bool | `false` | The privacy page describes the delivery through Cloudflare. Turn it on when Cloudflare proxies the requests and connects to your server with TLS. |
| privacyHetznerHosting | bool | `false` | The privacy page says that the site runs on a rented server in the European Union. It wins over `privacySelfHosting`. |
| privacyHetznerMail | bool | `false` | The privacy page says that emails are processed on your own mail server on a server rented from Hetzner. |
| privacySelfHosting | bool | `false` | The privacy page says that the site runs on your own hardware in Germany. |
| privacyUrl | string | `""` | Address of the privacy policy, for example `https://<host>/privacy/` for the page of this site. The footer links it. Empty means no link. |
| testImage.digest | string | `"sha256:7e4453d5b75226300a567e6b7b865d8c0da503d1550bbf5cd57849d69c8d9d4c"` | Digest of the test image. The default pins the tag. Renovate keeps all three values current. |
| testImage.repository | string | `"curlimages/curl"` | Repository of the image of `helm test`, a small image with `curl`. The test pods request the Services of the feed, the API and the frontend with it. |
| testImage.tag | string | `"8.24.0"` | Tag of the test image. |
