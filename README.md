<div align="center">

<h1>ostendorf.tech</h1>

**The website of Simon Ostendorf Veranstaltungstechnik.**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)

</div>

---

## ✨ What it is

The site shows services, bands and contact of an event technology business, in German and English. It runs as three images:

- `web`: the prerendered pages in German and English, served by `static-server` (`web/`). The browser loads the Instagram posts, the operator and the contact form from the API, at `https://api.<domain>/v1/…` or, without a host for the API, under `/api` on the host of the site.
- `api`: the contact form, the proxy for the Instagram posts and the facts of the operator, under `/v1`. It runs as one replica.
- `feed`: keeps the latest Instagram posts and their pictures in memory and serves them to the API. Visitors never connect to Instagram or Meta until they click a link.

## 🚀 Run it locally

```sh
mise install
task dev
```

`task up` builds the images and runs them through Compose. [CONTRIBUTING.md](CONTRIBUTING.md) lists the ports and the checks.

## ☸️ Install on Kubernetes

The chart is published as an OCI artifact. It holds only the feed for now. The API and the frontend come into it when their images exist.

```sh
helm install ostendorf-tech oci://ghcr.io/ostendorf-cloud/charts/ostendorf-tech \
  --version <version> \
  --namespace ostendorf-tech --create-namespace \
  --set feed.openBaoAddr=https://openbao.openbao.svc:8200 \
  --set feed.openBaoRole=ostendorf-tech-feed
```

The feed has no public route. [charts/ostendorf-tech/README.md](charts/ostendorf-tech/README.md) lists every value and the role and policy that the feed needs in OpenBao.

## 🌐 The web image

`web/` is a Nuxt 4 site on the shared `@ostendorf-cloud/ui` layer. `nuxt generate` prerenders the home page, the terms, the imprint and the privacy page under `/de-DE/` and `/en-US/`, and the pages at `/`, `/imprint/` and `/privacy/`, which send the visitor to a language. The image copies the files onto `static-server` (`build/web/Containerfile`). It listens on port 3000. `task dev` starts the Nuxt dev server at `http://localhost:3000`, `task build:web` writes `web/.output/public` and `task image:web` builds the image.

`api/openapi.yaml` is the contract with the API. `packages/api-client` holds the types generated from it: `task generate:api-client` writes them and `task check:api-client` fails when they are stale.

| Variable | Default | Meaning |
| --- | --- | --- |
| `STATIC_SERVER_VAR_API_URL` | none | Origin of the API on its own host, for example `https://api.ostendorf.tech`. The pages call it, and their `Content-Security-Policy` names it in `connect-src` and `img-src`. Without it the pages call `/api` on their own host. |
| `STATIC_SERVER_VAR_IMPRINT_URL` | none | Address of the imprint, for this site's own page `https://<host>/imprint/`. Without it the footer has no imprint link. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | none | Address of the privacy page, for this site's own page `https://<host>/privacy/`. Without it the footer has no privacy link. |
| `STATIC_SERVER_VAR_OPERATOR_NAME`, `…_STREET`, `…_POSTAL_CODE`, `…_CITY`, `…_EMAIL` | none | The operator. The imprint and the privacy page show their text only when all five are set. |
| `STATIC_SERVER_VAR_OPERATOR_COUNTRY`, `…_PHONE`, `…_REPRESENTATIVE`, `…_REGISTER`, `…_VAT_ID`, `…_CONTENT_RESPONSIBLE`, `…_DATA_PROTECTION` | none | Further lines of the operator. Each one adds its line. |
| `STATIC_SERVER_VAR_PRIVACY_SELF_HOSTING` | none | The privacy page describes hosting on your own hardware in Germany. |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_HOSTING` | none | It describes hosting on a rented server in the European Union. It wins over own hardware. |
| `STATIC_SERVER_VAR_PRIVACY_CLOUDFLARE` | none | It describes the delivery through Cloudflare. |
| `STATIC_SERVER_VAR_PRIVACY_HETZNER_MAIL` | none | It describes a mail server of your own on a server rented from Hetzner. |

static-server writes the values into the prerendered pages when it starts. Each value of `OPERATOR_*` is plain ASCII, so write `ue` for an umlaut. The four `PRIVACY_` switches are on with any text, also `false`: leave one unset to turn it off.

## ⚙️ Configuration of the API image

A variable marked with `_FILE` also reads its value from the file named in `<NAME>_FILE`. The API refuses to start when a required variable is missing and names every problem it finds.

| Variable | Default | Meaning |
| --- | --- | --- |
| `LISTEN_ADDR` | `:8080` | Address of the public listener. |
| `ADMIN_ADDR` | `:8081` | Address of `/healthz`, `/readyz` and `/metrics`. Must differ from `LISTEN_ADDR`. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `SITE_URL` | `https://ostendorf.tech` | Public address of the site. Its origin is the only origin that may send the contact form, and its host binds the proofs of work. |
| `API_URL` | none | Public origin of the API on its own host, for example `https://api.ostendorf.tech`, without a path. With it the API sends CORS headers for the origin of `SITE_URL` and no other one. Without it the API shares the host of the site and sends none. It must name another host than `SITE_URL`. |
| `TRUSTED_PROXIES` | none | Comma separated addresses or CIDR ranges of the proxies in front of the API. Only their `X-Forwarded-For` is believed. |
| `FEED_URL` | none | Address of the feed service. Without it `/v1/instagram` is always empty. |
| `FEED_REFRESH_INTERVAL` | `5m` | How often the posts are loaded again, 1 minute to 24 hours. |
| `SMTP_HOST` | none | Mail server. Without it the contact form answers 503 `not_configured`. |
| `SMTP_PORT` | `587` | Port 465 uses TLS from the first byte. Any other port must offer STARTTLS. |
| `SMTP_USERNAME`, `SMTP_USERNAME_FILE` | none | User name of the mail server. Set with the password or not at all. |
| `SMTP_PASSWORD`, `SMTP_PASSWORD_FILE` | none | Password of the mail server. The only secret of the API. |
| `SMTP_PLAIN` | `false` | Sends without TLS. Only for the local mail catcher. Refused with a user name or password. |
| `CONTACT_TO` | none, required | Address that receives the messages. |
| `CONTACT_FROM` | `ostendorf.tech <no-reply@ostendorf.cloud>` | Sender of the messages. |
| `CONTACT_RATE_LIMIT_BURST` | `5` | Submissions one client address may send within `CONTACT_RATE_LIMIT_PER`, 1 to 100000. |
| `CONTACT_RATE_LIMIT_PER` | `10m` | The period of that limit, 1 second to 24 hours. |
| `OPERATOR_NAME` | none, required | Name of the business. |
| `OPERATOR_CITY` | none, required | City of the business. |
| `OPERATOR_EMAIL` | none, required | Contact address of the business. |
| `OPERATOR_PHONE` | none | Phone number. Adds the phone and WhatsApp links of the contact section and the footer. It must be in international form (`+49 …`) for the WhatsApp link. Left out of the answer when empty. |

The API also limits `GET /v1/contact/challenge` to 10 requests per 20 seconds per client address and the whole process to 50 mails per hour. These two limits are not configurable.

`api version` and `api --version` print the version. `api healthcheck` is the container health check.

To see a contact mail locally, run `task dev` or `task up`, open `http://127.0.0.1:8025` and send the form through the frontend. Every mail the API sends shows there. A request by hand needs a solved challenge: `GET /v1/contact/challenge`, then the number whose SHA-256 of `salt` followed by the number equals `challenge`, sent as `pow` after three seconds.

## ⚙️ Configuration of the feed image

A variable marked with `_FILE` also reads its value from the file named in `<NAME>_FILE`.

| Variable | Default | Meaning |
| --- | --- | --- |
| `LISTEN_ADDR` | `:8080` | Address of the posts listener. Only the API may reach it. |
| `ADMIN_ADDR` | `:8081` | Address of `/healthz`, `/readyz` and `/metrics`. Must differ from `LISTEN_ADDR`. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `OPENBAO_ADDR` | none, required | Address of OpenBao. |
| `OPENBAO_AUTH_METHOD` | `kubernetes` | `kubernetes` or `token`. |
| `OPENBAO_AUTH_PATH` | `kubernetes` | Mount of the Kubernetes login. Kubernetes only. |
| `OPENBAO_ROLE` | none | Role of the Kubernetes login. Required with `kubernetes`. |
| `OPENBAO_JWT_FILE` | none | File with the service account token. Required with `kubernetes`. |
| `OPENBAO_TOKEN`, `OPENBAO_TOKEN_FILE` | none | Token for the `token` method. Required with `token`. |
| `OPENBAO_SECRET_PATH` | `instagram.com/api-tokens/data/simonostendorf.vtech` | KV v2 data path of the secret with the Instagram token. |
| `OPENBAO_SECRET_KEY_ACCESS_TOKEN` | `access_token` | Key of the token inside the secret. |
| `OPENBAO_SECRET_KEY_REFRESHED_AT` | `refreshed_at` | Key of the refresh time inside the secret. |
| `SYNC_INTERVAL` | `1h` | How often the posts are loaded again after the first success, 1 minute to 24 hours. Until then the feed retries every 1 to 30 seconds and logs the reason of each failed try. |
| `TOKEN_REFRESH_AGE` | `7d` | Age at which the token is refreshed, 1 to 50 days. |
| `API_VERSION` | `v23.0` | Version of Meta's Graph API. |
| `POST_COUNT` | `200` | Most posts kept, `0` for the maximum of 10000. Every post costs the bytes of its picture, so set `GOMEMLIMIT` to match. |
| `POSTS_PER_REQUEST` | `50` | Posts per call to Meta, 1 to 100. |

`feed version` and `feed --version` print the version. `feed healthcheck` is the container health check.

## 🔒 Security

Report a vulnerability as [SECURITY.md](SECURITY.md) describes.

## 📄 License

The code is under [Apache-2.0](LICENSE). The content of the site, meaning texts, legal texts, pictures, logos, customer names and profile data, is all rights reserved. [NOTICE](NOTICE) lists its files.
