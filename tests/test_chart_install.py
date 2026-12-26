# SPDX-License-Identifier: Apache-2.0
"""Tests of the pure parts of the chart install check."""

import json
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import chart_install  # noqa: E402

DIGEST = "sha256:" + "a" * 64


def event(path: str, operation: str, policies: list[str], kind: str = "response", **extra) -> str:
    body = {
        "type": kind,
        "request": {"path": path, "operation": operation},
        "auth": {"token_policies": policies},
        **extra,
    }
    return json.dumps(body)


class OpenBaoImage(unittest.TestCase):
    def test_it_reads_the_pinned_image_of_compose(self) -> None:
        compose = (ROOT / "compose.yaml").read_text()
        image = chart_install.openbao_image(compose)
        self.assertRegex(image, r"^quay\.io/openbao/openbao:[\w.]+@sha256:[0-9a-f]{64}$")

    def test_it_refuses_an_image_without_a_digest(self) -> None:
        with self.assertRaises(RuntimeError):
            chart_install.openbao_image("    image: quay.io/openbao/openbao:2.7.4\n")


class Manifest(unittest.TestCase):
    def documents(self) -> list[dict]:
        text = chart_install.openbao_manifest(f"quay.io/openbao/openbao:2@{DIGEST}")
        return [json.loads(part) for part in text.split("\n---\n")]

    def test_only_the_namespace_of_the_chart_reaches_openbao(self) -> None:
        policy = next(d for d in self.documents() if d["kind"] == "NetworkPolicy")
        rule = policy["spec"]["ingress"][0]
        selector = rule["from"][0]["namespaceSelector"]["matchLabels"]
        self.assertEqual(selector, {"kubernetes.io/metadata.name": chart_install.NAMESPACE})
        self.assertEqual(rule["ports"], [{"protocol": "TCP", "port": 8200}])
        self.assertEqual(len(policy["spec"]["ingress"]), 1)

    def test_the_namespace_is_the_one_the_chart_allows_for_openbao(self) -> None:
        values = (chart_install.CHART / "values.yaml").read_text()
        self.assertIn(f"kubernetes.io/metadata.name: {chart_install.OPENBAO_NAMESPACE}", values)

    def test_the_audit_device_comes_from_the_server_config_on_stdout(self) -> None:
        docs = self.documents()
        config = next(d for d in docs if d["kind"] == "ConfigMap")
        self.assertIn('audit "file" "stdout"', config["data"]["audit.hcl"])
        self.assertIn('file_path = "stdout"', config["data"]["audit.hcl"])
        deployment = next(d for d in docs if d["kind"] == "Deployment")
        pod = deployment["spec"]["template"]["spec"]
        container = pod["containers"][0]
        self.assertIn("-dev", container["args"])
        self.assertIn("-config=/config/audit.hcl", container["args"])
        self.assertEqual(container["volumeMounts"][0]["mountPath"], "/config")
        self.assertEqual(pod["volumes"][0]["configMap"]["name"], config["metadata"]["name"])

    def test_the_service_account_may_review_tokens(self) -> None:
        binding = next(d for d in self.documents() if d["kind"] == "ClusterRoleBinding")
        self.assertEqual(binding["roleRef"]["name"], "system:auth-delegator")


class Setup(unittest.TestCase):
    def test_the_audit_device_is_not_created_through_the_api(self) -> None:
        commands = chart_install.bao_commands("secret", "2026-01-01T00:00:00Z")
        self.assertFalse(any(c[0] == "audit" for c, _ in commands))

    def test_the_role_is_bound_to_the_service_account_of_the_feed(self) -> None:
        commands = chart_install.bao_commands("secret", "2026-01-01T00:00:00Z")
        role = next(c for c, _ in commands if c[1].startswith("auth/kubernetes/role/"))
        self.assertIn(f"bound_service_account_names={chart_install.FEED_NAME}", role)
        self.assertIn(f"bound_service_account_namespaces={chart_install.NAMESPACE}", role)

    def test_the_role_matches_the_install_values(self) -> None:
        values = (chart_install.CHART / "ci" / "install-values.yaml").read_text()
        self.assertIn(f"openBaoRole: {chart_install.ROLE}", values)
        self.assertIn(
            f"openBaoAddr: http://openbao.{chart_install.OPENBAO_NAMESPACE}.svc:8200", values
        )

    def test_the_policy_covers_the_default_secret_path_of_the_chart(self) -> None:
        values = (chart_install.CHART / "values.yaml").read_text()
        self.assertIn(f'openBaoSecretPath: "{chart_install.SECRET_PATH}"', values)
        self.assertIn(chart_install.SECRET_PATH, chart_install.policy_text())

    def test_the_secret_is_written_below_the_mount_without_data(self) -> None:
        commands = chart_install.bao_commands("secret", "2026-01-01T00:00:00Z")
        put = next(c for c, _ in commands if c[0] == "kv")
        self.assertEqual(put[2], "instagram.com/api-tokens/simonostendorf.vtech")

    def test_the_feed_name_is_the_name_the_chart_gives_the_service_account(self) -> None:
        self.assertEqual(chart_install.FEED_NAME, "site-ostendorf-tech-feed")


class Audit(unittest.TestCase):
    login = event("auth/kubernetes/login", "update", ["default", "feed"])
    read = event("instagram.com/api-tokens/data/simonostendorf.vtech", "read", ["feed"])

    def test_a_login_and_a_read_with_the_policy_are_found(self) -> None:
        log = f"2026-01-01 other line\n{self.login}\n{self.read}\n"
        self.assertEqual(chart_install.audit_findings(log), [])

    def test_a_missing_login_is_reported(self) -> None:
        findings = chart_install.audit_findings(self.read)
        self.assertEqual(len(findings), 1)
        self.assertIn("login", findings[0])

    def test_a_missing_read_is_reported(self) -> None:
        findings = chart_install.audit_findings(self.login)
        self.assertEqual(len(findings), 1)
        self.assertIn("read", findings[0])

    def test_a_failed_login_does_not_count(self) -> None:
        failed = event("auth/kubernetes/login", "update", ["feed"], error="permission denied")
        self.assertFalse(chart_install.has_login(chart_install.audit_events(failed)))

    def test_a_login_without_the_policy_does_not_count(self) -> None:
        other = event("auth/kubernetes/login", "update", ["default"])
        self.assertFalse(chart_install.has_login(chart_install.audit_events(other)))

    def test_a_request_entry_does_not_count_as_an_answer(self) -> None:
        request = event("auth/kubernetes/login", "update", ["feed"], kind="request")
        self.assertFalse(chart_install.has_login(chart_install.audit_events(request)))

    def test_a_write_of_the_secret_is_not_a_read(self) -> None:
        write = event("instagram.com/api-tokens/data/simonostendorf.vtech", "update", ["feed"])
        self.assertFalse(chart_install.has_secret_read(chart_install.audit_events(write)))

    def test_lines_that_are_no_json_are_skipped(self) -> None:
        events = chart_install.audit_events("{broken\n[1]\n\nplain\n" + self.login)
        self.assertEqual(len(events), 1)


class Refusal(unittest.TestCase):
    def test_a_refused_connection_and_a_timeout_count(self) -> None:
        self.assertTrue(chart_install.is_refusal("command terminated with exit code 7"))
        self.assertTrue(chart_install.is_refusal("command terminated with exit code 28"))

    def test_any_other_failure_is_a_broken_test(self) -> None:
        self.assertFalse(chart_install.is_refusal("command terminated with exit code 6"))
        self.assertFalse(chart_install.is_refusal("pod client not found"))


class Pull(unittest.TestCase):
    def test_it_pulls_the_pinned_image_inside_the_cluster_container(self) -> None:
        compose = (ROOT / "compose.yaml").read_text()
        image = chart_install.openbao_image(compose)
        self.assertEqual(
            chart_install.pull_command("docker", image),
            ["docker", "exec", chart_install.CLUSTER, "crictl", "pull", image],
        )
        self.assertRegex(image, r":[\w.]+@sha256:[0-9a-f]{64}$")


class FailingFixture(unittest.TestCase):
    def setUp(self) -> None:
        self.commands: list[list[str]] = []
        self.diagnosed = 0
        real_run, real_diagnose = chart_install.run, chart_install.diagnose
        self.addCleanup(setattr, chart_install, "run", real_run)
        self.addCleanup(setattr, chart_install, "diagnose", real_diagnose)

        def run(command, **_: object) -> str:
            self.commands.append(list(command))
            if "rollout" in command:
                raise RuntimeError("0 of 1 updated replicas are available")
            return ""

        def diagnose() -> None:
            self.diagnosed += 1

        chart_install.run = run
        chart_install.diagnose = diagnose

    def test_a_failing_rollout_of_openbao_prints_the_diagnosis_and_raises(self) -> None:
        with self.assertRaises(RuntimeError):
            chart_install.start_openbao("quay.io/openbao/openbao:2.7.4@sha256:" + "a" * 64)
        self.assertEqual(self.diagnosed, 1)
        self.assertTrue(any("rollout" in command for command in self.commands))


class Commands(unittest.TestCase):
    def test_the_install_uses_the_local_image_and_never_pulls(self) -> None:
        command = chart_install.install_command()
        self.assertIn("feed.imagePullPolicy=Never", command)
        self.assertIn("feed.imageTag=local", command)
        self.assertIn("feed.imageRepository=localhost/ostendorf-tech-feed", command)
        self.assertIn("feed.networkPolicyEnabled=true", command)
        self.assertIn("--rollback-on-failure", command)
        self.assertIn("--wait", command)

    def test_the_install_values_exist_and_set_the_one_test_only_value(self) -> None:
        values = (chart_install.CHART / "ci" / "install-values.yaml").read_text()
        self.assertIn("readinessProbePath: /healthz", values)

    def test_the_install_values_do_not_mask_the_start_retry_of_the_feed(self) -> None:
        values = (chart_install.CHART / "ci" / "install-values.yaml").read_text()
        self.assertNotIn("syncInterval", values)

    def test_the_install_uses_the_local_images_of_the_api_and_the_frontend(self) -> None:
        command = chart_install.install_command()
        for component in ("api", "frontend"):
            self.assertIn(f"{component}.imagePullPolicy=Never", command)
            self.assertIn(f"{component}.imageTag=local", command)
            self.assertIn(
                f"{component}.imageRepository=localhost/ostendorf-tech-{component}", command
            )
            self.assertIn(f"{component}.networkPolicyEnabled=true", command)

    def test_every_image_is_built_from_its_containerfile(self) -> None:
        commands = chart_install.build_commands("podman")
        built = {
            command[command.index("-f") + 1]: command[command.index("-t") + 1]
            for command in commands
        }
        self.assertEqual(
            built,
            {
                "build/feed/Containerfile": chart_install.FEED,
                "build/api/Containerfile": chart_install.API,
                "build/web/Containerfile": chart_install.FRONTEND,
            },
        )
        for command in commands:
            self.assertEqual(command[-1], ".")

    def test_the_install_values_admit_one_namespace_for_the_api_and_the_frontend(self) -> None:
        values = (chart_install.CHART / "ci" / "install-values.yaml").read_text()
        namespace = f"kubernetes.io/metadata.name: {chart_install.INGRESS_NAMESPACE}"
        self.assertEqual(values.count(namespace), 2)
        self.assertNotIn(chart_install.OTHER_NAMESPACE, values)

    def test_the_names_are_the_names_the_chart_gives_the_services(self) -> None:
        self.assertEqual(chart_install.API_NAME, "site-ostendorf-tech-api")
        self.assertEqual(chart_install.FRONTEND_NAME, "site-ostendorf-tech-frontend")

    def test_the_served_requests_are_those_of_the_test_pods(self) -> None:
        urls = [url for url, _, _ in chart_install.served_requests()]
        self.assertEqual(
            urls,
            [
                f"http://{chart_install.API_HOST}:8080/v1/operator",
                f"http://{chart_install.FRONTEND_HOST}:3000/",
                f"http://{chart_install.FRONTEND_HOST}:3000/de-DE/imprint/",
            ],
        )
        pod = (chart_install.CHART / "templates" / "tests" / "test-api.yaml").read_text()
        self.assertIn("/v1/operator", pod)

    def test_a_failed_step_prints_the_pods_their_description_and_their_logs(self) -> None:
        commands = [" ".join(c) for c in chart_install.diagnostic_commands("ns")]
        self.assertTrue(any(c.endswith("get pods --output wide") for c in commands))
        self.assertTrue(any("describe pods" in c for c in commands))
        self.assertTrue(any("logs" in c and "--all-containers" in c for c in commands))
        self.assertTrue(any("get events" in c for c in commands))
        self.assertTrue(all("--namespace ns" in c for c in commands))

    def test_the_cluster_keeps_the_network_policy_controller(self) -> None:
        command = chart_install.cluster_command("podman", 6443)
        self.assertIn("--privileged", command)
        self.assertNotIn("--disable-network-policy", command)

    def test_the_cluster_image_is_pinned_by_tag_and_digest(self) -> None:
        self.assertRegex(chart_install.K3S_IMAGE, r":v[\w.+-]+@sha256:[0-9a-f]{64}$")

    def test_the_client_image_is_the_pinned_test_image(self) -> None:
        self.assertRegex(chart_install.test_image(), r"@sha256:[0-9a-f]{64}$")

    def test_the_scraper_namespace_is_the_default_of_the_chart(self) -> None:
        values = (chart_install.CHART / "values.yaml").read_text()
        self.assertIn(f"kubernetes.io/metadata.name: {chart_install.SCRAPER_NAMESPACE}", values)


if __name__ == "__main__":
    unittest.main()
