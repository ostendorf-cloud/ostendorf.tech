# SPDX-License-Identifier: Apache-2.0
"""Installs the chart into a throwaway k3s cluster with the images built from this tree.

It builds the images of the feed, the API and the frontend, starts k3s in a privileged container
with its NetworkPolicy controller on, imports the images, and runs OpenBao in development mode in
the namespace `openbao`, behind a NetworkPolicy that admits only the namespace of the chart. OpenBao
gets a file audit device on stdout from its server configuration, the Kubernetes login at
`kubernetes`, a role bound to the service account of the feed, a policy for the secret and a
generated fake token. The chart is installed with the NetworkPolicy on, and the script waits until
the pods are ready.

The fake token is refused by Meta, and the host of Meta is not configurable, so the feed never
turns ready. The install values therefore point the readiness probe at `/healthz`. The script
proves what a ready feed would need instead:

- the audit log of OpenBao shows a successful login at `auth/kubernetes/login` that carries the
  policy of the role, and a read of the secret with that policy: the Kubernetes login works through
  the policy;
- `/readyz` on the admin port answers 503 to a pod of the namespace of the scraper;
- a pod of another namespace cannot reach the posts port of the feed or OpenBao, and a pod of the
  scraper namespace cannot reach the posts port either;
- a pod of the namespace that the install values admit for the API and the frontend, which stands
  for the ingress controller, gets `/v1/operator` from the API and `/` and `/de-DE/imprint/` from
  the frontend, the same requests as the test pods; a pod of another namespace cannot reach the API
  on its public or admin port or the frontend.

The API has no mail server in the test, so its contact form is off and it needs no SMTP settings.

`helm test` runs the test pods of all three components, the release is upgraded, and `helm test` and
the requests run again. The
cluster is deleted at the end, also after a failure.

Usage:
    python scripts/chart_install.py [--engine podman]
"""

from __future__ import annotations

import argparse
import json
import os
import re
import secrets
import socket
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable, Sequence
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHART = ROOT / "charts" / "ostendorf-tech"
CLUSTER = "ostendorf-tech-ci"
NAMESPACE = "ostendorf-tech"
RELEASE = "site"
FEED = "localhost/ostendorf-tech-feed:local"
API = "localhost/ostendorf-tech-api:local"
FRONTEND = "localhost/ostendorf-tech-frontend:local"
K3S_IMAGE = "docker.io/rancher/k3s:v1.37.3-k3s1@sha256:80bfd663457d6bab8f12c97a6023bd681ceca2a3e9de8279e995665a33a2b956"  # noqa: E501
OPENBAO_NAMESPACE = "openbao"
OPENBAO_PORT = 8200
OPENBAO_ROOT_TOKEN = "ci-root-token"  # noqa: S105 - the token of a throwaway development server
# The default scraper namespace of the chart, a pod of another namespace, and the role of OpenBao.
SCRAPER_NAMESPACE = "monitoring"
OTHER_NAMESPACE = "ostendorf-other"
# The namespace that the install values admit for the API and the frontend. It stands for the
# ingress controller.
INGRESS_NAMESPACE = "ostendorf-ingress"
ROLE = "feed"
POLICY = "feed"
SECRET_MOUNT = "instagram.com/api-tokens"
SECRET_NAME = "simonostendorf.vtech"
SECRET_PATH = f"{SECRET_MOUNT}/data/{SECRET_NAME}"
# The names that the chart gives the feed for the release RELEASE.
FEED_NAME = f"{RELEASE}-ostendorf-tech-feed"
API_NAME = f"{RELEASE}-ostendorf-tech-api"
FRONTEND_NAME = f"{RELEASE}-ostendorf-tech-frontend"


def openbao_image(compose: str) -> str:
    """The pinned OpenBao image of compose.yaml, so the install test runs what development runs."""
    found = re.search(
        r"^\s+image:\s*(\S*openbao/openbao:\S+@sha256:[0-9a-f]{64})\s*$", compose, re.M
    )
    if found is None:
        raise RuntimeError("compose.yaml has no pinned OpenBao image")
    return found.group(1)


def openbao_manifest(image: str) -> str:
    """OpenBao in development mode: in memory, unsealed, with a fixed root token. Test use only.
    Only the namespace of the chart may reach it, on its port. The service account may review the
    tokens of the Kubernetes login."""
    docs = [
        {"apiVersion": "v1", "kind": "Namespace", "metadata": {"name": OPENBAO_NAMESPACE}},
        {
            "apiVersion": "v1",
            "kind": "ServiceAccount",
            "metadata": {"name": "openbao", "namespace": OPENBAO_NAMESPACE},
        },
        {
            "apiVersion": "rbac.authorization.k8s.io/v1",
            "kind": "ClusterRoleBinding",
            "metadata": {"name": "openbao-token-review"},
            "roleRef": {
                "apiGroup": "rbac.authorization.k8s.io",
                "kind": "ClusterRole",
                "name": "system:auth-delegator",
            },
            "subjects": [
                {"kind": "ServiceAccount", "name": "openbao", "namespace": OPENBAO_NAMESPACE}
            ],
        },
        {
            "apiVersion": "v1",
            "kind": "ConfigMap",
            "metadata": {"name": "openbao-config", "namespace": OPENBAO_NAMESPACE},
            "data": {"audit.hcl": AUDIT_CONFIG},
        },
        {
            "apiVersion": "apps/v1",
            "kind": "Deployment",
            "metadata": {"name": "openbao", "namespace": OPENBAO_NAMESPACE},
            "spec": {
                "replicas": 1,
                "selector": {"matchLabels": {"app": "openbao"}},
                "template": {
                    "metadata": {"labels": {"app": "openbao"}},
                    "spec": {
                        "serviceAccountName": "openbao",
                        "volumes": [{"name": "config", "configMap": {"name": "openbao-config"}}],
                        "containers": [
                            {
                                "name": "openbao",
                                "image": image,
                                "args": [
                                    "server",
                                    "-dev",
                                    f"-dev-root-token-id={OPENBAO_ROOT_TOKEN}",
                                    f"-dev-listen-address=0.0.0.0:{OPENBAO_PORT}",
                                    "-config=/config/audit.hcl",
                                ],
                                "securityContext": {"capabilities": {"add": ["IPC_LOCK"]}},
                                "ports": [{"name": "api", "containerPort": OPENBAO_PORT}],
                                "readinessProbe": {"tcpSocket": {"port": "api"}},
                                "volumeMounts": [
                                    {"name": "config", "mountPath": "/config", "readOnly": True}
                                ],
                            }
                        ],
                    },
                },
            },
        },
        {
            "apiVersion": "v1",
            "kind": "Service",
            "metadata": {"name": "openbao", "namespace": OPENBAO_NAMESPACE},
            "spec": {
                "selector": {"app": "openbao"},
                "ports": [{"name": "api", "port": OPENBAO_PORT, "targetPort": "api"}],
            },
        },
        {
            "apiVersion": "networking.k8s.io/v1",
            "kind": "NetworkPolicy",
            "metadata": {"name": "openbao", "namespace": OPENBAO_NAMESPACE},
            "spec": {
                "podSelector": {"matchLabels": {"app": "openbao"}},
                "policyTypes": ["Ingress"],
                "ingress": [
                    {
                        "from": [
                            {
                                "namespaceSelector": {
                                    "matchLabels": {"kubernetes.io/metadata.name": NAMESPACE}
                                }
                            }
                        ],
                        "ports": [{"protocol": "TCP", "port": OPENBAO_PORT}],
                    }
                ],
            },
        },
    ]
    return "\n---\n".join(json.dumps(doc) for doc in docs)


# The audit device comes from the server configuration. Since OpenBao 2.3.2 the API creates one
# only when the server config allows it, and the development mode does not.
AUDIT_CONFIG = 'audit "file" "stdout" {\n  options {\n    file_path = "stdout"\n  }\n}\n'


def policy_text() -> str:
    """The policy that the feed needs: read the secret and write it back when it refreshes."""
    return f'path "{SECRET_PATH}" {{\n  capabilities = ["read", "create", "update"]\n}}\n'


def bao_commands(token: str, refreshed_at: str) -> list[tuple[list[str], str | None]]:
    """The setup of OpenBao: the login, the role, the policy and the secret.
    Each entry is the arguments of `bao` and the text for its standard input."""
    return [
        (["auth", "enable", "kubernetes"], None),
        (
            [
                "write",
                "auth/kubernetes/config",
                "kubernetes_host=https://kubernetes.default.svc:443",
            ],
            None,
        ),  # fmt: skip
        (["policy", "write", POLICY, "-"], policy_text()),
        (
            [
                "write",
                f"auth/kubernetes/role/{ROLE}",
                f"bound_service_account_names={FEED_NAME}",
                f"bound_service_account_namespaces={NAMESPACE}",
                f"token_policies={POLICY}",
                "ttl=1h",
            ],
            None,
        ),  # fmt: skip
        (["secrets", "enable", f"-path={SECRET_MOUNT}", "kv-v2"], None),
        (
            [
                "kv",
                "put",
                f"{SECRET_MOUNT}/{SECRET_NAME}",
                f"access_token={token}",
                f"refreshed_at={refreshed_at}",
            ],
            None,
        ),  # fmt: skip
    ]


def audit_events(log: str) -> list[dict]:
    """The JSON objects among the lines of the OpenBao log. Other lines are skipped."""
    events = []
    for line in log.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if isinstance(event, dict):
            events.append(event)
    return events


def _carries_policy(event: dict) -> bool:
    auth = event.get("auth") or {}
    policies = (auth.get("token_policies") or []) + (auth.get("policies") or [])
    return POLICY in policies


def has_login(events: Sequence[dict]) -> bool:
    """A successful Kubernetes login that issued a token with the policy of the role."""
    return any(
        event.get("type") == "response"
        and not event.get("error")
        and (event.get("request") or {}).get("path") == "auth/kubernetes/login"
        and _carries_policy(event)
        for event in events
    )


def has_secret_read(events: Sequence[dict]) -> bool:
    """A successful read of the secret by a token with the policy of the role."""
    return any(
        event.get("type") == "response"
        and not event.get("error")
        and (event.get("request") or {}).get("path") == SECRET_PATH
        and (event.get("request") or {}).get("operation") == "read"
        and _carries_policy(event)
        for event in events
    )


def audit_findings(log: str) -> list[str]:
    """What the audit log lacks of the login and the read."""
    events = audit_events(log)
    findings = []
    if not has_login(events):
        findings.append(f"audit: no successful login at auth/kubernetes/login with policy {POLICY}")
    if not has_secret_read(events):
        findings.append(f"audit: no read of {SECRET_PATH} with policy {POLICY}")
    return findings


def build_commands(engine: str) -> list[list[str]]:
    """The builds of the images of the feed, the API and the frontend. The directory of the
    frontend is called web."""
    return [
        [engine, "build", "-f", f"build/{directory}/Containerfile", "-t", image, "."]
        for directory, image in (("feed", FEED), ("api", API), ("web", FRONTEND))
    ]


def install_command(values_file: str = "install-values.yaml") -> list[str]:
    """The helm install, with the local images and no pull."""
    sets: list[str] = []
    for component, image in (("feed", FEED), ("api", API), ("frontend", FRONTEND)):
        repository, _, tag = image.rpartition(":")
        sets += [
            "--set", f"{component}.imageRepository={repository}",
            "--set", f"{component}.imageTag={tag}",
            "--set", f"{component}.imagePullPolicy=Never",
        ]  # fmt: skip
    return [
        "helm", "upgrade", "--install", RELEASE, str(CHART), "--namespace", NAMESPACE,
        "--create-namespace", "--wait", "--wait-for-jobs", "--rollback-on-failure",
        "--timeout", "180s",
        "--values", str(CHART / "ci" / values_file),
        *sets,
        "--set", "feed.networkPolicyEnabled=true",
        "--set", "api.networkPolicyEnabled=true",
        "--set", "frontend.networkPolicyEnabled=true",
    ]  # fmt: skip


def diagnostic_commands(namespace: str) -> list[list[str]]:
    """What to print when a step fails: the pods, their description with the events, the logs of
    every container and the events of the namespace."""
    base = ["kubectl", "--namespace", namespace]
    return [
        [*base, "get", "pods", "--output", "wide"],
        [*base, "describe", "pods"],
        [*base, "logs", "--selector", "app.kubernetes.io/instance=" + RELEASE,
         "--all-containers", "--prefix", "--ignore-errors", "--tail", "100"],
        [*base, "get", "events", "--sort-by", ".lastTimestamp"],
    ]  # fmt: skip


def diagnose() -> None:
    """Prints the state of the cluster. A command that fails is skipped."""
    for namespace in (NAMESPACE, OPENBAO_NAMESPACE):
        for command in diagnostic_commands(namespace):
            print("== diagnosis:", " ".join(command), flush=True)
            print(run(command, check=False), flush=True)
    # The whole log of the feed and the whole log of OpenBao, which holds the audit entries.
    workloads = [(NAMESPACE, name) for name in (FEED_NAME, API_NAME, FRONTEND_NAME)]
    for namespace, workload in [*workloads, (OPENBAO_NAMESPACE, "openbao")]:
        logs = ["kubectl", "--namespace", namespace, "logs", f"deployment/{workload}"]
        print("== diagnosis:", " ".join(logs), flush=True)
        print(run(logs, check=False), flush=True)


def run(command: Sequence[str], check: bool = True, stdin: str | None = None) -> str:
    print("+", " ".join(command), flush=True)
    result = subprocess.run(  # noqa: S603
        list(command),
        cwd=ROOT,
        check=False,
        input=stdin,
        text=True,
        capture_output=True,
    )
    if check and result.returncode != 0:
        raise RuntimeError(f"{command[0]} failed: {result.stdout}{result.stderr}")
    return result.stdout


def free_port() -> int:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def retry(command: Sequence[str], timeout: float = 120, until: Callable[[str], bool] = bool) -> str:
    """Runs a command until it succeeds and its output satisfies `until`. After the timeout it
    raises the last error, or says that the output never satisfied `until`."""
    deadline = time.monotonic() + timeout
    while True:
        try:
            output = run(command)
            if until(output.strip()):
                return output
            error = RuntimeError(f"{command[0]} gave no usable output: {output!r}")
        except RuntimeError as caught:
            error = caught
        if time.monotonic() > deadline:
            raise error
        time.sleep(2)


def cluster_command(engine: str, port: int) -> list[str]:
    """The container of k3s. It keeps the NetworkPolicy controller, and leaves out what the test
    does not need. The API answers on the loopback address only."""
    return [
        engine, "run", "--detach", "--name", CLUSTER, "--privileged",
        "--tmpfs", "/run", "--tmpfs", "/var/run",
        "--publish", f"127.0.0.1:{port}:6443", K3S_IMAGE,
        "server", "--disable", "traefik", "--disable", "servicelb",
        "--disable", "metrics-server", "--tls-san", "127.0.0.1",
    ]  # fmt: skip


def test_image() -> str:
    """The image of the client pods: the image of `helm test`, pinned in values.yaml."""
    values = (CHART / "values.yaml").read_text()
    block = re.search(r"^testImage:\n((?:[ \t]+.*\n|\n)+)", values, re.M)
    if block is None:
        raise RuntimeError("values.yaml has no testImage")

    def field(name: str) -> str:
        found = re.search(rf'^\s+{name}: "?([^"\s]+)"?\s*$', block.group(1), re.M)
        if found is None:
            raise RuntimeError(f"testImage.{name} is missing in values.yaml")
        return found.group(1)

    return f"{field('repository')}:{field('tag')}@{field('digest')}"


def start_cluster(engine: str, kubeconfig: Path) -> None:
    """Starts k3s and writes a kubeconfig that points at the published port."""
    port = free_port()
    run([engine, "rm", "--force", CLUSTER], check=False)
    run(cluster_command(engine, port))
    config = retry([engine, "exec", CLUSTER, "cat", "/etc/rancher/k3s/k3s.yaml"])
    kubeconfig.write_text(config.replace("https://127.0.0.1:6443", f"https://127.0.0.1:{port}"))
    kubeconfig.chmod(0o600)
    os.environ["KUBECONFIG"] = str(kubeconfig)
    # k3s writes the kubeconfig before the node registers and before CoreDNS exists, and a wait
    # on a missing object fails at once. So wait until they exist, then wait until they are ready.
    # `kubectl get node` exits 0 with no output while no node exists, so look at the output.
    retry(["kubectl", "get", "node", "--no-headers"])
    retry(["kubectl", "--namespace", "kube-system", "get", "deployment/coredns"])
    run(["kubectl", "wait", "--for=condition=Ready", "node", "--all", "--timeout", "120s"])
    run([
        "kubectl", "--namespace", "kube-system", "rollout", "status", "deployment/coredns",
        "--timeout", "120s",
    ])  # fmt: skip


def load_image(engine: str, image: str) -> None:
    """Imports an image into the containerd of k3s, through a pipe from `<engine> save`."""
    save = [engine, "save", image]
    load = [engine, "exec", "--interactive", CLUSTER, "ctr", "--namespace", "k8s.io",
            "images", "import", "-"]  # fmt: skip
    print("+", " ".join(save), "|", " ".join(load), flush=True)
    with subprocess.Popen(save, cwd=ROOT, stdout=subprocess.PIPE) as saver:  # noqa: S603
        loaded = subprocess.run(  # noqa: S603
            load, cwd=ROOT, check=False, stdin=saver.stdout, capture_output=True, text=True
        )
        if saver.stdout is not None:
            saver.stdout.close()
    if saver.returncode != 0 or loaded.returncode != 0:
        raise RuntimeError(f"importing {image} failed: {loaded.stdout}{loaded.stderr}")
    listed = run([engine, "exec", CLUSTER, "ctr", "--namespace", "k8s.io", "images", "list",
                  "--quiet"])  # fmt: skip
    if image not in listed.split():
        raise RuntimeError(f"the cluster does not list {image} after the import:\n{listed}")


def pull_command(engine: str, image: str) -> list[str]:
    """Pulls an image into the image store of the kubelet, by the digest of its reference, so a
    pod with the policy `IfNotPresent` starts without going to the registry."""
    return [engine, "exec", CLUSTER, "crictl", "pull", image]


def start_openbao(image: str) -> None:
    """Runs OpenBao and sets it up for the feed. The setup runs inside the pod on its loopback
    address, so the NetworkPolicy of the namespace does not matter for it. The image is pulled
    before, and a failure prints the diagnosis."""
    run(["kubectl", "apply", "-f", "-"], stdin=openbao_manifest(image))
    try:
        run([
            "kubectl", "--namespace", OPENBAO_NAMESPACE, "rollout", "status",
            "deployment/openbao", "--timeout", "180s",
        ])  # fmt: skip
        setup_openbao()
    except RuntimeError:
        diagnose()
        raise


def setup_openbao() -> None:
    token = secrets.token_urlsafe(24)
    refreshed_at = datetime.now(UTC).strftime("%Y-%m-%dT%H:%M:%SZ")
    for arguments, stdin in bao_commands(token, refreshed_at):
        command = [
            "kubectl", "--namespace", OPENBAO_NAMESPACE, "exec", "--stdin", "deployment/openbao",
            "--", "env", f"BAO_ADDR=http://127.0.0.1:{OPENBAO_PORT}",
            f"BAO_TOKEN={OPENBAO_ROOT_TOKEN}", "bao", *arguments,
        ]  # fmt: skip
        # The token is a generated test value and still never goes to the output.
        shown = [
            part if not part.startswith("access_token=") else "access_token=***" for part in command
        ]
        print("+", " ".join(shown), flush=True)
        result = subprocess.run(  # noqa: S603
            command, cwd=ROOT, check=False, input=stdin or "", text=True, capture_output=True
        )
        if result.returncode != 0:
            raise RuntimeError(f"bao {arguments[0]} failed: {result.stdout}{result.stderr}")


def client_pod_commands(namespace: str) -> list[list[str]]:
    """Creates a namespace with a pod that holds `curl` and waits."""
    return [
        ["kubectl", "create", "namespace", namespace],
        # The service account is created a moment after the namespace, and a pod needs it.
        ["kubectl", "--namespace", namespace, "wait", "--for=create", "serviceaccount/default",
         "--timeout", "60s"],
        ["kubectl", "--namespace", namespace, "run", "client", "--image", test_image(),
         "--restart=Never", "--command", "--", "sleep", "3600"],
        ["kubectl", "--namespace", namespace, "wait", "--for=condition=Ready", "pod/client",
         "--timeout", "120s"],
    ]  # fmt: skip


def create_clients() -> None:
    for namespace in (SCRAPER_NAMESPACE, OTHER_NAMESPACE, INGRESS_NAMESPACE):
        for command in client_pod_commands(namespace):
            try:
                run(command)
            except RuntimeError:
                diagnose()
                raise


FEED_HOST = f"{FEED_NAME}.{NAMESPACE}.svc"
API_HOST = f"{API_NAME}.{NAMESPACE}.svc"
FRONTEND_HOST = f"{FRONTEND_NAME}.{NAMESPACE}.svc"
OPENBAO_HOST = f"openbao.{OPENBAO_NAMESPACE}.svc"


def curl(namespace: str, *arguments: str) -> str:
    """Runs curl in the client pod of a namespace. Unlike a port-forward, which goes through the
    kubelet, a request from a pod meets the NetworkPolicy."""
    return run([
        "kubectl", "--namespace", namespace, "exec", "client", "--", "curl", "--silent",
        "--show-error", "--max-time", "5", *arguments,
    ])  # fmt: skip


def status_of(namespace: str, url: str) -> str:
    """The HTTP status that a URL answers to the client pod of a namespace."""
    return curl(namespace, "--output", "/dev/null", "--write-out", "%{http_code}", url).strip()


def is_refusal(error: str) -> bool:
    """curl exits with 7 when the connection is refused and with 28 on a timeout, which is how a
    policy drops packets. Any other failure is a broken test, not a refusal."""
    return re.search(r"exit code (7|28)\b", error) is not None


def check_refused(name: str, namespace: str, url: str) -> list[str]:
    """The client pod of a namespace must not reach a URL."""
    try:
        curl(namespace, "--output", "/dev/null", url)
    except RuntimeError as error:
        if not is_refusal(str(error)):
            raise
        print(f"policy: {name} is refused, as it must")
        return []
    return [f"policy: {name} was reachable"]


def check_requests() -> list[str]:
    """The requests that prove the policies, the readiness of the unsynced feed and the answers of
    the API and the frontend."""
    findings: list[str] = []
    # The feed has no valid token, so its readiness stays red. The scraper must still reach it.
    ready = retry(
        [
            "kubectl", "--namespace", SCRAPER_NAMESPACE, "exec", "client", "--", "curl",
            "--silent", "--max-time", "5", "--output", "/dev/null", "--write-out", "%{http_code}",
            f"http://{FEED_HOST}:8081/readyz",
        ],
        until=lambda out: out == "503",
    )  # fmt: skip
    print(f"readyz answers {ready.strip()}, as it must without a valid token")
    findings += check_refused(
        "a pod of another namespace on the posts port", OTHER_NAMESPACE, f"http://{FEED_HOST}:8080/"
    )
    findings += check_refused(
        "a pod of the scraper namespace on the posts port",
        SCRAPER_NAMESPACE,
        f"http://{FEED_HOST}:8080/",
    )
    findings += check_refused(
        "a pod of another namespace on the admin port", OTHER_NAMESPACE, f"http://{FEED_HOST}:8081/"
    )
    findings += check_refused(
        "a pod of another namespace on OpenBao",
        OTHER_NAMESPACE,
        f"http://{OPENBAO_HOST}:{OPENBAO_PORT}/v1/sys/health",
    )
    findings += check_served()
    findings += check_refused_components()
    return findings


def served_requests() -> list[tuple[str, str, str | None]]:
    """The requests of the test pods: the URL, the status they expect and the start of the content
    type they expect, if any."""
    return [
        (f"http://{API_HOST}:8080/v1/operator", "200", None),
        (f"http://{FRONTEND_HOST}:3000/", "200", "text/html"),
        (f"http://{FRONTEND_HOST}:3000/de-DE/imprint/", "200", None),
    ]


def check_served() -> list[str]:
    """A pod of the admitted namespace gets the answers that the test pods get. The policy
    controller of k3s takes a moment to admit a new pod, so each request is tried again."""
    findings: list[str] = []
    for url, status, content_type in served_requests():
        try:
            retry(
                [
                    "kubectl", "--namespace", INGRESS_NAMESPACE, "exec", "client", "--", "curl",
                    "--silent", "--max-time", "5", "--output", "/dev/null",
                    "--write-out", "%{http_code} %{content_type}", url,
                ],
                timeout=60,
                until=lambda out, s=status, t=content_type: out.startswith(s)
                and (t is None or t in out),
            )  # fmt: skip
        except RuntimeError as error:
            findings.append(
                f"policy: the admitted namespace did not get {status} from {url}: {error}"
            )
        else:
            print(f"GET {url}: {status}, as it must from the admitted namespace")
    return findings


def check_refused_components() -> list[str]:
    """A pod outside the admitted namespaces reaches neither the API nor the frontend."""
    findings: list[str] = []
    for name, url in (
        ("the API on its public port", f"http://{API_HOST}:8080/v1/operator"),
        ("the API on its admin port", f"http://{API_HOST}:8081/healthz"),
        ("the frontend", f"http://{FRONTEND_HOST}:3000/"),
    ):
        findings += check_refused(f"a pod of another namespace on {name}", OTHER_NAMESPACE, url)
    # The scraper namespace may reach the admin port of the API, and nothing else of it.
    findings += check_refused(
        "a pod of the scraper namespace on the public port of the API",
        SCRAPER_NAMESPACE,
        f"http://{API_HOST}:8080/v1/operator",
    )
    return findings


def check_audit() -> list[str]:
    """The Kubernetes login and the read of the secret appear in the audit log of OpenBao.

    The first login of the feed is refused until the network policy admits the pod. The start
    retry of the feed must log in within a minute, so this waits 60 seconds at most.
    """
    command = ["kubectl", "--namespace", OPENBAO_NAMESPACE, "logs", "deployment/openbao"]
    deadline = time.monotonic() + 60
    while True:
        findings = audit_findings(run(command))
        if not findings or time.monotonic() > deadline:
            return findings
        time.sleep(3)


def install() -> None:
    """Installs or upgrades the chart. A failure prints the state of the cluster."""
    try:
        run(install_command())
    except RuntimeError:
        diagnose()
        raise


def helm_test(timeout: str = "120s") -> None:
    try:
        run(["helm", "test", RELEASE, "--namespace", NAMESPACE, "--timeout", timeout, "--logs"])
    except RuntimeError:
        diagnose()
        raise


def main(argv: Sequence[str]) -> int:
    parser = argparse.ArgumentParser(description=(__doc__ or "").splitlines()[0])
    parser.add_argument("--engine", default="podman")
    args = parser.parse_args(argv)
    for command in build_commands(args.engine):
        run(command)
    findings: list[str] = []
    try:
        with tempfile.TemporaryDirectory() as tmp:
            start_cluster(args.engine, Path(tmp) / "kubeconfig")
            for image in (FEED, API, FRONTEND):
                load_image(args.engine, image)
            openbao = openbao_image((ROOT / "compose.yaml").read_text())
            for image in (openbao, test_image()):
                retry(pull_command(args.engine, image), timeout=300)
            start_openbao(openbao)
            create_clients()
            install()
            audit = check_audit()
            if audit:
                # The release is still installed, so the logs hold the cause.
                diagnose()
            findings += audit
            helm_test()
            findings += check_requests()
            install()  # the upgrade
            helm_test()
            findings += check_requests()
            run(["helm", "uninstall", RELEASE, "--namespace", NAMESPACE, "--wait"])
    finally:
        run([args.engine, "rm", "--force", CLUSTER], check=False)
    for finding in findings:
        print(f"chart install: {finding}", file=sys.stderr)
    print("chart install:", "failed" if findings else "ok")
    return 1 if findings else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
