<div align="center">

<h1>ostendorf.tech</h1>

**The website of Simon Ostendorf Veranstaltungstechnik.**

</div>

---

## ✨ What it is

The site shows services, bands and contact of an event technology business, in German and English. It runs as three images:

- `web`: the prerendered pages in German and English, served by `static-server` (`web/`). The browser loads the Instagram posts, the operator and the contact form from the API on its own origin under `/api`.
- `api`: the contact form and the proxy for the Instagram posts. Not in this repository yet.
- `feed`: keeps the latest Instagram posts and their pictures in memory and serves them to the API. Visitors never connect to Instagram or Meta until they click a link.

## 🚀 Run it locally

```sh
mise install
task dev
```

`task up` builds the images and runs them through Compose. [CONTRIBUTING.md](CONTRIBUTING.md) lists the ports and the checks.

## 🌐 The web image

`web/` is a Nuxt 4 site on the shared `@ostendorf-cloud/ui` layer. `nuxt generate` prerenders `/de/`, `/en/`, `/de/terms/` and `/en/terms/`, and the image copies the files onto `static-server` (`build/web/Containerfile`). It listens on port 3000. `task dev` starts the Nuxt dev server on `127.0.0.1:3000`, `task build:web` writes `web/.output/public` and `task image:web` builds the image.

`api/openapi.yaml` is the contract with the API. `packages/api-client` holds the types generated from it: `task generate:api-client` writes them and `task check:api-client` fails when they are stale.

| Variable | Default | Meaning |
| --- | --- | --- |
| `STATIC_SERVER_VAR_IMPRINT_URL` | none | Address of the imprint on the central legal site. Without it the footer has no imprint link. |
| `STATIC_SERVER_VAR_PRIVACY_URL` | none | Address of the privacy page. Without it the footer has no privacy link. |

The values reach the browser through `/config.json`. The site does not know the name of the legal site.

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
| `SYNC_INTERVAL` | `1h` | How often the posts are loaded again, 1 minute to 24 hours. |
| `TOKEN_REFRESH_AGE` | `7d` | Age at which the token is refreshed, 1 to 50 days. |
| `API_VERSION` | `v23.0` | Version of Meta's Graph API. |
| `POST_COUNT` | `200` | Most posts kept, `0` for the maximum of 10000. Every post costs the bytes of its picture, so set `GOMEMLIMIT` to match. |
| `POSTS_PER_REQUEST` | `50` | Posts per call to Meta, 1 to 100. |

`feed version` and `feed --version` print the version. `feed healthcheck` is the container health check.

## 🔒 Security

Report a vulnerability as [SECURITY.md](SECURITY.md) describes.

## 📄 License

All rights reserved. See [LICENSE](LICENSE).
