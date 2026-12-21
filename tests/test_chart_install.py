# SPDX-License-Identifier: Apache-2.0
"""Tests of the chart install check, with every command replaced."""

import base64
import sys
import unittest
from collections.abc import Sequence
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import chart_install  # noqa: E402

FIXTURE = (ROOT / "charts" / "wishlist" / "ci" / "postgres-fixture.yaml").read_text()


class Recorder:
    """Records commands. A capture answers with what the step looks for."""

    def __init__(self, failing: str | None = None, phase: str = "Succeeded") -> None:
        self.commands: list[list[str]] = []
        self.written: dict[str, str] = {}
        self.pauses: list[float] = []
        self.failing = failing
        self.phase = phase

    def __call__(self, command: Sequence[str]) -> int:
        self.commands.append(list(command))
        if self.failing and self.failing in command:
            return 1
        return 0

    def capture(self, command: Sequence[str]) -> tuple[int, str]:
        self.commands.append(list(command))
        if "--raw" in command:
            # An answer that holds the text every address is checked for.
            return 0, " ".join(text for _, _, _, text in chart_install.ADDRESSES)
        if "cat" in command:
            return 0, "server: https://127.0.0.1:6443"
        if "policy-probe" in command:
            return 0, "no response\nblocked\n"
        return 0, self.phase

    def write(self, path: str, text: str) -> None:
        self.written[path] = text

    def go(self, engine: str = "docker") -> int:
        return chart_install.run_install(
            engine, "c1", "/tmp/x", 40000, self, self.capture, self.write, self.pauses.append
        )

    def flat(self) -> list[str]:
        return [" ".join(c) for c in self.commands]


class EngineTest(unittest.TestCase):
    def test_the_engine_is_the_first_word(self) -> None:
        self.assertEqual(chart_install.engine_of("podman compose"), "podman")
        self.assertEqual(chart_install.engine_of("docker compose"), "docker")


class SaveCommandTest(unittest.TestCase):
    def test_docker_saves_one_platform(self) -> None:
        self.assertEqual(
            chart_install.save_command("docker", "img", "a.tar", "x86_64"),
            ["docker", "save", "--output", "a.tar", "--platform", "linux/amd64", "img"],
        )
        self.assertIn("linux/arm64", chart_install.save_command("docker", "i", "a", "aarch64"))

    def test_podman_has_no_platform_flag(self) -> None:
        self.assertEqual(
            chart_install.save_command("podman", "img", "a.tar", "arm64"),
            ["podman", "save", "--output", "a.tar", "img"],
        )


class ClusterTest(unittest.TestCase):
    def test_k3s_is_pinned_by_tag_and_digest(self) -> None:
        self.assertRegex(
            chart_install.K3S_IMAGE, r"^rancher/k3s:v[\d.]+-k3s\d@sha256:[0-9a-f]{64}$"
        )

    def test_the_cluster_keeps_the_network_policy_controller(self) -> None:
        command = " ".join(chart_install.cluster_command("docker", "c1", 40000))
        self.assertIn("--privileged", command)
        self.assertIn("127.0.0.1:40000:6443", command)
        self.assertNotIn("disable-network-policy", command)
        self.assertNotIn("flannel-backend=none", command)

    def test_the_database_sits_in_its_own_namespace_behind_a_policy(self) -> None:
        self.assertIn("kind: NetworkPolicy", FIXTURE)
        self.assertIn("kubernetes.io/metadata.name: wishlist", FIXTURE)
        self.assertIn("port: 5432", FIXTURE)
        self.assertNotIn("namespace:", FIXTURE)


class InstallArgumentsTest(unittest.TestCase):
    def test_points_the_chart_at_the_local_images_and_never_pulls(self) -> None:
        joined = " ".join(chart_install.install_arguments())
        self.assertIn("api.image.repository=localhost/wishlist-api", joined)
        self.assertIn("app.image.repository=localhost/wishlist-app", joined)
        self.assertIn("docs.image.repository=localhost/wishlist-docs", joined)
        self.assertIn("landing.image.repository=localhost/wishlist-landing", joined)
        self.assertEqual(joined.count("image.pullPolicy=Never"), 4)

    def test_switches_the_landing_page_on_with_a_host_of_its_own(self) -> None:
        joined = " ".join(chart_install.install_arguments())
        self.assertIn("landing.enabled=true", joined)
        self.assertIn("landing.host=my-wishes.example.test", joined)
        self.assertNotIn("landing.host=example.test", joined)

    def test_switches_on_what_production_has(self) -> None:
        joined = " ".join(chart_install.install_arguments())
        for part in (
            "networkPolicyEnabled=true",
            "ingress.enabled=true",
            "host=example.test",
            "docs.enabled=true",
            "docs.host=docs.example.test",
        ):
            self.assertIn(part, joined)

    def test_reads_the_database_from_a_secret_by_name(self) -> None:
        joined = " ".join(chart_install.install_arguments())
        self.assertIn("database.existingSecret=wishlist-database", joined)
        self.assertNotIn("postgres://", joined)

    def test_reads_the_second_factor_key_from_a_secret_by_name(self) -> None:
        joined = " ".join(chart_install.install_arguments())
        self.assertIn("totp.existingSecret=wishlist-totp", joined)


class RunInstallTest(unittest.TestCase):
    def test_runs_every_step_and_removes_the_cluster(self) -> None:
        run = Recorder()
        self.assertEqual(run.go(), 0)
        self.assertEqual(sum(c.startswith("helm test") for c in run.flat()), 3)
        self.assertEqual(run.commands[-1], ["docker", "rm", "--force", "--volumes", "c1"])

    def test_the_kubeconfig_points_at_the_published_port(self) -> None:
        run = Recorder()
        run.go()
        self.assertEqual(run.written["/tmp/x/kubeconfig"], "server: https://127.0.0.1:40000")

    def test_imports_the_images_before_the_install(self) -> None:
        run = Recorder()
        run.go()
        flat = run.flat()
        imports = [i for i, c in enumerate(flat) if " images import " in c]
        install = next(i for i, c in enumerate(flat) if c.startswith("helm install"))
        self.assertEqual(len(imports), 5)
        self.assertTrue(all(i < install for i in imports))

    def test_installs_with_the_flags_that_make_the_hook_count(self) -> None:
        run = Recorder()
        run.go()
        install = next(c for c in run.flat() if c.startswith("helm install"))
        for flag in ("--wait", "--wait-for-jobs", "--rollback-on-failure"):
            self.assertIn(flag, install)

    def test_the_policy_is_proven_before_the_install(self) -> None:
        run = Recorder()
        run.go()
        flat = run.flat()
        probe = next(i for i, c in enumerate(flat) if "policy-probe" in c)
        install = next(i for i, c in enumerate(flat) if c.startswith("helm install"))
        self.assertLess(probe, install)

    def test_a_policy_that_blocks_nothing_fails_the_check(self) -> None:
        class Open(Recorder):
            def capture(self, command: Sequence[str]) -> tuple[int, str]:
                if "policy-probe" in command:
                    self.commands.append(list(command))
                    return 0, "accepting connections\n"
                return super().capture(command)

        run = Open()
        self.assertEqual(run.go(), 1)
        self.assertFalse(any(c.startswith("helm install") for c in run.flat()))
        self.assertEqual(run.commands[-1], ["docker", "rm", "--force", "--volumes", "c1"])

    def test_waits_for_the_cluster_with_pauses(self) -> None:
        class Late(Recorder):
            def capture(self, command: Sequence[str]) -> tuple[int, str]:
                if "cat" in command and not self.pauses:
                    self.commands.append(list(command))
                    return 1, ""
                return super().capture(command)

        run = Late()
        self.assertEqual(run.go(), 0)
        self.assertEqual(run.pauses[:1], [2])

    def test_a_failed_install_prints_the_diagnosis_and_removes_the_cluster(self) -> None:
        run = Recorder(failing="install")
        self.assertEqual(run.go(), 1)
        flat = run.flat()
        self.assertFalse(any(c.startswith("helm test") for c in flat))
        for needle in (
            "describe pods",
            "get events",
            "component=migrate",
            "component=api",
            "logs pod/postgres",
            "get pods,jobs,networkpolicies --all-namespaces",
        ):
            self.assertTrue(any(needle in c for c in flat), needle)
        self.assertEqual(run.commands[-1], ["docker", "rm", "--force", "--volumes", "c1"])


class AddressesTest(unittest.TestCase):
    def test_loads_every_address_through_its_service(self) -> None:
        run = Recorder()
        run.go()
        loads = [c for c in run.flat() if "get --raw" in c]
        self.assertEqual(len(loads), len(chart_install.ADDRESSES))
        for service in ("app:http", "docs:http", "api-metrics:metrics"):
            self.assertTrue(any(f"services/wishlist-{service}/proxy" in c for c in loads))

    def test_a_page_without_the_address_fails_the_check(self) -> None:
        class Silent(Recorder):
            def capture(self, command: Sequence[str]) -> tuple[int, str]:
                if "--raw" in command:
                    self.commands.append(list(command))
                    return 0, ""
                return super().capture(command)

        run = Silent()
        self.assertEqual(run.go(), 1)
        self.assertEqual(run.commands[-1], ["docker", "rm", "--force", "--volumes", "c1"])


class SecretsTest(unittest.TestCase):
    def test_the_database_password_is_generated_for_each_run(self) -> None:
        first, second = Recorder(), Recorder()
        first.go()
        second.go()

        def password(run: Recorder) -> str:
            line = next(c for c in run.flat() if "generic postgres-credentials" in c)
            return line.split("--from-literal=password=")[1]

        self.assertGreaterEqual(len(password(first)), 32)
        self.assertNotEqual(password(first), password(second))

    def test_the_connection_string_uses_the_generated_password(self) -> None:
        run = Recorder()
        run.go()
        flat = run.flat()
        password = next(c for c in flat if "generic postgres-credentials" in c).split("password=")[
            1
        ]
        secret = next(c for c in flat if "generic wishlist-database" in c)
        self.assertIn(f"--from-literal=database-url=postgres://wishlist:{password}@", secret)

    def test_the_second_factor_key_is_32_random_bytes_in_base64(self) -> None:
        keys = []
        for _ in range(2):
            run = Recorder()
            run.go()
            secret = next(c for c in run.flat() if "generic wishlist-totp" in c)
            keys.append(secret.split("--from-literal=totp-key=")[1])
        for key in keys:
            self.assertEqual(len(base64.b64decode(key, validate=True)), 32)
        self.assertNotEqual(keys[0], keys[1])

    def test_the_fixture_reads_the_password_from_the_secret(self) -> None:
        self.assertIn("name: postgres-credentials", FIXTURE)
        self.assertNotIn(
            "value: wishlist\n", FIXTURE.split("POSTGRES_PASSWORD")[1].split("POSTGRES_DB")[0]
        )


class UpgradeAndTestPodTest(unittest.TestCase):
    def test_upgrades_twice_with_the_hook_and_tests_after_each(self) -> None:
        run = Recorder()
        run.go()
        upgrades = [c for c in run.flat() if c.startswith("helm upgrade")]
        self.assertEqual(len(upgrades), 2)
        self.assertIn("api.logLevel=debug", upgrades[0])
        self.assertIn("ci/hardening-off.yaml", upgrades[1])
        for upgrade in upgrades:
            self.assertIn("--wait-for-jobs", upgrade)

    def test_a_test_that_never_ran_fails_the_check(self) -> None:
        run = Recorder(phase="")
        self.assertEqual(run.go(), 1)
        self.assertEqual(run.commands[-1], ["docker", "rm", "--force", "--volumes", "c1"])
        self.assertFalse(any(c.startswith("helm upgrade") for c in run.flat()))

    def test_a_test_pod_that_failed_fails_the_check(self) -> None:
        self.assertEqual(Recorder(phase="Failed").go(), 1)


class MainTest(unittest.TestCase):
    def test_wrong_usage_returns_two(self) -> None:
        self.assertEqual(chart_install.main(["chart_install.py"]), 2)


if __name__ == "__main__":
    unittest.main()
