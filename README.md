<div align="center">

<h1>ostendorf.tech</h1>

**The website of Simon Ostendorf Veranstaltungstechnik.**

</div>

---

## ✨ What it is

The site shows services, bands and contact of an event technology business, in German and English. It runs as three images:

- `frontend`: the prerendered pages, served by `static-server`. Not in this repository yet.
- `api`: the contact form and the proxy for the Instagram posts. Not in this repository yet.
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
