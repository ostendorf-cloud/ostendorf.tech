# Contributing

## Set up

```sh
mise install
git config core.hooksPath hooks/git
```

The commit hook needs `python3` on the path.

## Run it locally

You need a container engine. Set `COMPOSE="docker compose"` when you use Docker. The default is Podman.

```sh
task dev    # the mail catcher and the fake feed service in Compose, the API on the host, the Nuxt dev server
task up     # build the images and run everything from them
task down   # stop
task reset  # stop and remove the volumes
```

| Service | Address |
| --- | --- |
| web | `http://127.0.0.1:3000` |
| api, public | `http://127.0.0.1:8082` |
| api, health and metrics | `http://127.0.0.1:8083` |
| mailpit, web page | `http://127.0.0.1:8025` |
| mailpit, SMTP | `127.0.0.1:1025` |
| feed, posts | `http://127.0.0.1:8080` |
| feed, health and metrics | `http://127.0.0.1:8081` |
| fakefeed | `http://127.0.0.1:9081` |
| OpenBao (development mode) | `http://127.0.0.1:8200` |

`task dev` runs the API on the host and the Nuxt dev server with reload. No proxy for `/api` runs in front of the web site, so the sections that need the API stay empty and the operator texts read neutrally. `task up` serves the built site on the same port.

`task dev` does not start the feed. `task up` does. It calls Meta, so with the fake token it stays unready locally. The API of this stack reads `fakefeed`, which answers like the feed with drawn sample posts.

## Checks

```sh
task check
```

The web checks need Node and pnpm from `mise install`. `task check:web-prerender` builds the site first.

`task generate` writes `internal/apigen` and the types of `packages/api-client` from `api/openapi.yaml`. `check:generate` and `check:api-client` fail when the committed files differ.

Each check is its own task named `check:<name>`. CI runs one job per check. `check:go-test` runs with the race detector, which needs a C compiler.

## Commits and pull requests

- Conventional Commit: `type(scope): subject`, at most 72 characters.
- Every commit is signed and has a `Signed-off-by` line: `git commit -s`.
- Three checks guard this: `commit-subjects`, `commit-signoff` and `commit-signatures`.
- One feature per pull request, with its tests and its documentation.
- Pull requests are squash merged.
