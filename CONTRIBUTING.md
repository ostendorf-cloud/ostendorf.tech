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
task dev    # OpenBao with a fake token and the fake feed service in Compose, the feed on the host
task up     # build the images and run everything from them
task down   # stop
task reset  # stop and remove the volumes
```

| Service | Address |
| --- | --- |
| feed, posts | `http://127.0.0.1:8080` |
| feed, health and metrics | `http://127.0.0.1:8081` |
| fakefeed | `http://127.0.0.1:9081` |
| OpenBao (development mode) | `http://127.0.0.1:8200` |

The feed calls Meta. With the fake token it stays unready locally. The API of this stack reads `fakefeed`, which answers like the feed with drawn sample posts.

## Checks

```sh
task check
```

Each check is its own task named `check:<name>`. CI runs one job per check. `check:go-test` runs with the race detector, which needs a C compiler.

The chart in `charts/ostendorf-tech` has five checks:

| Check | What it proves |
| --- | --- |
| `check:chart-lint` | `ct lint` accepts the chart with every values file in `ci/`. |
| `check:chart-unittest` | The `helm unittest` suites in `charts/ostendorf-tech/tests` pass. The task installs the plugin at a pinned version into `.task/helm-plugins`. |
| `check:chart-kubeconform` | The rendered chart is valid Kubernetes 1.33 for every values file in `ci/`. |
| `check:chart-docs` | `charts/ostendorf-tech/README.md` is the file that `helm-docs` writes. Run `helm-docs --chart-search-root charts` after you change a value. |
| `check:chart-install` | The chart installs into a throwaway k3s cluster with the feed image built from this tree and OpenBao behind a NetworkPolicy. It proves the Kubernetes login in the audit log of OpenBao, runs `helm test`, upgrades and tests again. |

`check:chart-install` needs a container engine that may run a privileged container. Set `ENGINE=docker` when you use Docker. The default is Podman.

`task release:image NAME=feed` builds the feed image for amd64 and arm64 with QEMU and pushes nothing. The release workflow publishes the image and the chart.

## Commits and pull requests

- Conventional Commit: `type(scope): subject`, at most 72 characters.
- Every commit is signed and has a `Signed-off-by` line: `git commit -s`.
- Three checks guard this: `commit-subjects`, `commit-signoff` and `commit-signatures`.
- One feature per pull request, with its tests and its documentation.
- Pull requests are squash merged.
