# SPDX-License-Identifier: Apache-2.0
"""Tests of the image run check, with the container engine replaced."""

import socket
import sys
import unittest
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import image_run  # noqa: E402


class FakeClock:
    def __init__(self) -> None:
        self.now = 0.0
        self.sleeps: list[float] = []

    def clock(self) -> float:
        return self.now

    def sleep(self, seconds: float) -> None:
        self.sleeps.append(seconds)
        self.now += seconds


class FakeSteps:
    """Records the calls of check_image."""

    def __init__(self, up: int = 0, healthy: bool = True, ready: bool = True) -> None:
        self.calls: list[str] = []
        self._up, self._healthy, self._ready = up, healthy, ready

    def steps(self) -> image_run.Steps:
        return image_run.Steps(
            up=self.up,
            healthy=lambda: self.record("healthy", self._healthy),
            ready=lambda: self.record("ready", self._ready),
            logs=lambda: self.calls.append("logs"),
            down=lambda: self.calls.append("down"),
        )

    def up(self) -> int:
        self.calls.append("up")
        return self._up

    def record(self, name: str, value: bool) -> bool:
        self.calls.append(name)
        return value


class WaitUntilTest(unittest.TestCase):
    def test_returns_true_when_the_check_passes_later(self) -> None:
        fake = FakeClock()
        answers = iter([False, False, True])
        result = image_run.wait_until(lambda: next(answers), 10, 2, fake.clock, fake.sleep)
        self.assertTrue(result)
        self.assertEqual(fake.sleeps, [2, 2])

    def test_returns_false_after_the_timeout(self) -> None:
        fake = FakeClock()
        result = image_run.wait_until(lambda: False, 5, 2, fake.clock, fake.sleep)
        self.assertFalse(result)
        self.assertGreaterEqual(fake.now, 5)

    def test_checks_once_when_it_passes_at_once(self) -> None:
        fake = FakeClock()
        self.assertTrue(image_run.wait_until(lambda: True, 5, 2, fake.clock, fake.sleep))
        self.assertEqual(fake.sleeps, [])


class CheckImageTest(unittest.TestCase):
    def run_check(self, fake: FakeSteps) -> int:
        clock = FakeClock()
        return image_run.check_image(fake.steps(), 6, 2, clock.clock, clock.sleep)

    def test_success_stops_the_project(self) -> None:
        fake = FakeSteps()
        self.assertEqual(self.run_check(fake), 0)
        self.assertEqual(fake.calls, ["up", "healthy", "ready", "down"])

    def test_a_landing_browser_problem_fails_and_stops_the_project(self) -> None:
        fake = FakeSteps()
        steps = fake.steps()
        steps.landing_browser = lambda: False
        self.assertEqual(image_run.check_image(steps, 10, 1, FakeClock().clock, lambda _: None), 1)
        self.assertEqual(fake.calls[-2:], ["logs", "down"])

    def test_a_landing_page_that_never_answers_fails(self) -> None:
        fake = FakeSteps()
        steps = fake.steps()
        steps.landing_ready = lambda: False
        clock = FakeClock()
        self.assertEqual(image_run.check_image(steps, 6, 2, clock.clock, clock.sleep), 1)
        self.assertEqual(fake.calls[-2:], ["logs", "down"])

    def test_a_browser_problem_fails_and_stops_the_project(self) -> None:
        fake = FakeSteps()
        steps = fake.steps()
        steps.browser = lambda: fake.record("browser", False)
        clock = FakeClock()
        self.assertEqual(image_run.check_image(steps, 6, 2, clock.clock, clock.sleep), 1)
        self.assertEqual(fake.calls[-3:], ["browser", "logs", "down"])

    def test_a_docs_browser_problem_fails_and_stops_the_project(self) -> None:
        fake = FakeSteps()
        steps = fake.steps()
        steps.docs_browser = lambda: False
        self.assertEqual(image_run.check_image(steps, 10, 1, FakeClock().clock, lambda _: None), 1)
        self.assertEqual(fake.calls[-2:], ["logs", "down"])

    def test_a_docs_site_that_never_answers_fails_before_the_browser(self) -> None:
        fake = FakeSteps()
        steps = fake.steps()
        steps.docs_ready = lambda: False
        steps.browser = lambda: fake.record("browser", True)
        clock = FakeClock()
        self.assertEqual(image_run.check_image(steps, 6, 2, clock.clock, clock.sleep), 1)
        self.assertNotIn("browser", fake.calls)

    def test_failed_up_stops_the_project_and_never_waits(self) -> None:
        fake = FakeSteps(up=1)
        self.assertEqual(self.run_check(fake), 1)
        self.assertEqual(fake.calls, ["up", "logs", "down"])

    def test_never_healthy_prints_the_logs_and_stops_the_project(self) -> None:
        fake = FakeSteps(healthy=False)
        self.assertEqual(self.run_check(fake), 1)
        self.assertNotIn("ready", fake.calls)
        self.assertEqual(fake.calls[-2:], ["logs", "down"])

    def test_healthy_but_never_ready_fails(self) -> None:
        fake = FakeSteps(ready=False)
        self.assertEqual(self.run_check(fake), 1)
        self.assertEqual(fake.calls[-2:], ["logs", "down"])


GOOD_HEADERS = {
    "Content-Security-Policy": (
        "default-src 'self'; script-src 'self' 'sha256-x'; frame-ancestors 'none'"
    ),
    "X-Content-Type-Options": "nosniff",
    "Referrer-Policy": "same-origin",
    "Cross-Origin-Opener-Policy": "same-origin",
}
API = "http://localhost:8080"


def good_fetch(path: str) -> tuple[int, dict[str, str], str]:
    bodies = {
        "/healthz": '{"status":"ok"}',
        "/config.json": '{"api_url":"' + API + '"}',
        "/en-US/login": '<div id="__nuxt"></div>',
    }
    return 200, dict(GOOD_HEADERS), bodies[path]


DOCS_CSP = (
    "default-src 'self'; script-src 'self' 'wasm-unsafe-eval' 'sha256-x'; frame-ancestors 'none'"
)


def good_docs_fetch(path: str) -> tuple[int, dict[str, str], str]:
    headers = {**GOOD_HEADERS, "Content-Security-Policy": DOCS_CSP}
    bodies = {
        "/healthz": '{"status":"ok"}',
        "/": '<a href="en-US/">',
        "/en-US": '<a href="/en-US/getting-started/what-is-wishlist">',
        "/de-DE": '<a href="/de-DE/getting-started/what-is-wishlist">',
        "/en-US/guides/share-a-guest-link": "the guest link",
        "/llms.txt": "# wishlist",
        "/no-such-page": "not found",
    }
    return (404 if path == "/no-such-page" else 200), headers, bodies[path]


class DocsProblemsTest(unittest.TestCase):
    def test_a_good_site_has_no_problems(self) -> None:
        self.assertEqual(image_run.docs_problems(good_docs_fetch), [])

    def test_a_page_that_answers_200_for_an_unknown_path_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            _, headers, body = good_docs_fetch(path)
            return 200, headers, body

        self.assertEqual(image_run.docs_problems(fetch), ["/no-such-page: status 200, want 404"])

    def test_wasm_is_allowed_but_unsafe_code_is_not(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_docs_fetch(path)
            headers["Content-Security-Policy"] = DOCS_CSP + "; style-src 'unsafe-inline'"
            return status, headers, body

        self.assertEqual(len(image_run.docs_problems(fetch)), len(image_run.DOCS_PAGES))

    def test_a_policy_without_wasm_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_docs_fetch(path)
            headers["Content-Security-Policy"] = (
                "default-src 'self'; script-src 'self'; frame-ancestors 'none'"
            )
            return status, headers, body

        self.assertEqual(len(image_run.docs_problems(fetch)), len(image_run.DOCS_PAGES))

    def test_a_connection_error_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            raise ConnectionRefusedError("refused")

        self.assertEqual(len(image_run.docs_problems(fetch)), len(image_run.DOCS_PAGES))


def good_landing_fetch(path: str) -> tuple[int, dict[str, str], str]:
    bodies = {
        "/healthz": '{"status":"ok"}',
        "/": "window.localStorage.getItem('ui-locale')",
        "/imprint/": "window.localStorage.getItem('ui-locale')",
        "/privacy/": "window.localStorage.getItem('ui-locale')",
        "/en-US/imprint/": "<h1>Imprint</h1>",
        "/de-DE/imprint/": "<h1>Impressum</h1>",
        "/en-US/privacy/": "<h1>Privacy policy</h1>",
        "/de-DE/privacy/": "<h1>Datenschutzerklärung</h1>",
        "/en-US/": "Wish lists where gifts stay a surprise.",
        "/de-DE/": "Wunschlisten, bei denen Geschenke eine Überraschung bleiben.",
        "/robots.txt": "Sitemap: https://my-wishes.de/sitemap.xml",
        "/sitemap.xml": "<urlset></urlset>",
    }
    status = 200 if path in bodies else 404
    return status, dict(GOOD_HEADERS), bodies.get(path, "not found")


class LandingProblemsTest(unittest.TestCase):
    def test_a_good_landing_page_has_no_problems(self) -> None:
        self.assertEqual(image_run.landing_problems(good_landing_fetch), [])

    def test_the_legal_pages_are_checked_in_both_languages(self) -> None:
        paths = [path for path, status, _ in image_run.LANDING_PAGES if status == 200]
        for page in ("imprint", "privacy"):
            for path in (f"/{page}/", f"/en-US/{page}/", f"/de-DE/{page}/"):
                self.assertIn(path, paths)

    def test_the_operator_of_the_check_is_complete_and_invented(self) -> None:
        compose = (ROOT / "compose.yaml").read_text(encoding="utf-8")
        for name in image_run.OPERATOR_SETTINGS:
            self.assertIn(f"${{{name}:-}}", compose)
        self.assertTrue(image_run.OPERATOR_SETTINGS["OPERATOR_EMAIL"].endswith("@example.com"))

    def test_a_missing_page_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_landing_fetch(path)
            return (404 if path == "/de-DE/" else status), headers, body

        self.assertEqual(image_run.landing_problems(fetch), ["/de-DE/: status 404, want 200"])

    def test_a_page_that_answers_with_a_redirect_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_landing_fetch(path)
            return (301 if path == "/en-US/" else status), headers, body

        self.assertEqual(image_run.landing_problems(fetch), ["/en-US/: status 301, want 200"])

    def test_the_landing_pages_are_the_addresses_that_answer_200(self) -> None:
        paths = [path for path, status, _ in image_run.LANDING_PAGES if status == 200]
        self.assertIn("/en-US/", paths)
        self.assertIn("/de-DE/", paths)

    def test_the_landing_fetch_does_not_follow_a_redirect(self) -> None:
        request = urllib.request.Request("http://127.0.0.1/en-US")
        handler = image_run.NoRedirect()
        self.assertIsNone(
            handler.redirect_request(request, None, 301, "Moved", {}, "http://127.0.0.1/en-US/")
        )

    def test_an_old_guest_link_that_is_redirected_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_landing_fetch(path)
            return (302 if path == "/s/some-token" else status), headers, body

        self.assertEqual(image_run.landing_problems(fetch), ["/s/some-token: status 302, want 404"])

    def test_unsafe_code_in_the_policy_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_landing_fetch(path)
            headers["Content-Security-Policy"] += "; script-src 'unsafe-inline'"
            return status, headers, body

        self.assertEqual(len(image_run.landing_problems(fetch)), len(image_run.LANDING_PAGES))

    def test_a_connection_error_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            raise ConnectionRefusedError("refused")

        self.assertEqual(len(image_run.landing_problems(fetch)), len(image_run.LANDING_PAGES))


class PageProblemsTest(unittest.TestCase):
    def fetch_with(self, body: str, status: int = 200) -> image_run.Fetch:
        return lambda path: (status, {}, body)

    def test_a_page_with_the_links_has_no_problems(self) -> None:
        body = '<a href="https://legal.example.test/imprint">Imprint</a>'
        problems = image_run.page_problems(
            self.fetch_with(body),
            "/x",
            ["https://legal.example.test/imprint"],
            ["site-config.json"],
        )
        self.assertEqual(problems, [])

    def test_a_missing_link_a_placeholder_and_a_settings_file_are_reported(self) -> None:
        body = '<a href="https://__ss_imprint_url__.invalid">x</a> site-config.json'
        problems = image_run.page_problems(
            self.fetch_with(body),
            "/x",
            ["https://legal.example.test/imprint"],
            ["site-config.json"],
        )
        self.assertEqual(len(problems), 3)

    def test_a_wrong_status_is_reported(self) -> None:
        self.assertTrue(image_run.page_problems(self.fetch_with("", status=404), "/x", [], []))


class SettingsProblemsTest(unittest.TestCase):
    def fetch_with(self, body: str, status: int = 200, cache: str = "no-cache") -> image_run.Fetch:
        return lambda path: (status, {"Cache-Control": cache}, body)

    def test_a_file_with_the_settings_has_no_problems(self) -> None:
        body = '{"imprint_url":"https://legal.example.test/imprint",'
        body += '"privacy_url":"https://legal.example.test/privacy"}'
        problems = image_run.settings_problems(
            self.fetch_with(body), "/site-config.json", image_run.LEGAL_SETTINGS
        )
        self.assertEqual(problems, [])

    def test_a_missing_value_is_reported(self) -> None:
        problems = image_run.settings_problems(
            self.fetch_with("{}"), "/config.json", image_run.LEGAL_SETTINGS
        )
        self.assertEqual(len(problems), 2)
        self.assertIn("imprint_url", problems[0])

    def test_a_wrong_status_cache_and_body_are_reported(self) -> None:
        want = image_run.LEGAL_SETTINGS
        self.assertTrue(image_run.settings_problems(self.fetch_with("{}", status=404), "/x", want))
        self.assertTrue(
            image_run.settings_problems(self.fetch_with("{}", cache="max-age=60"), "/x", {})
        )
        self.assertEqual(
            image_run.settings_problems(self.fetch_with("<html>"), "/x", want),
            ["/x: the body is no JSON"],
        )

    def test_a_connection_error_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            raise ConnectionRefusedError("refused")

        self.assertEqual(len(image_run.settings_problems(fetch, "/x", {})), 1)


class AppProblemsTest(unittest.TestCase):
    def test_a_good_app_has_no_problems(self) -> None:
        self.assertEqual(image_run.app_problems(good_fetch, API), [])

    def test_a_wrong_status_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_fetch(path)
            return (404 if path == "/en-US/login" else status), headers, body

        self.assertEqual(image_run.app_problems(fetch, API), ["/en-US/login: status 404"])

    def test_a_missing_header_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_fetch(path)
            headers.pop("Referrer-Policy")
            return status, headers, body

        problems = image_run.app_problems(fetch, API)
        self.assertEqual(len(problems), 3)
        self.assertIn("Referrer-Policy", problems[0])

    def test_unsafe_code_in_the_policy_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            status, headers, body = good_fetch(path)
            headers["Content-Security-Policy"] += "; script-src 'self' 'unsafe-inline'"
            return status, headers, body

        self.assertEqual(len(image_run.app_problems(fetch, API)), 3)

    def test_a_wrong_api_url_is_reported(self) -> None:
        problems = image_run.app_problems(good_fetch, "http://other:1")
        self.assertEqual(problems, ["/config.json: the body lacks http://other:1"])

    def test_a_connection_error_is_reported(self) -> None:
        def fetch(path: str) -> tuple[int, dict[str, str], str]:
            raise ConnectionRefusedError("refused")

        self.assertEqual(len(image_run.app_problems(fetch, API)), 3)


class ComposeCommandTest(unittest.TestCase):
    def test_splits_the_command_and_adds_project_and_profile(self) -> None:
        self.assertEqual(
            image_run.compose_command("podman compose", "p1"),
            ["podman", "compose", "--project-name", "p1", "--profile", "app"],
        )


class FreePortTest(unittest.TestCase):
    def test_the_port_can_be_bound(self) -> None:
        port = image_run.free_port()
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            sock.bind(("127.0.0.1", port))


class FreePortsTest(unittest.TestCase):
    def test_every_published_port_of_compose_gets_a_port(self) -> None:
        compose = (ROOT / "compose.yaml").read_text()
        ports = image_run.free_ports(iter(range(9000, 9100)).__next__)
        self.assertEqual(set(ports), set(image_run.PORT_VARIABLES))
        # The object store port is one of them, so the check runs next to `task dev`.
        self.assertIn("S3_PORT", ports)
        self.assertEqual(len(set(ports.values())), len(ports))
        for name in ports:
            self.assertIn("${" + name, compose, f"compose.yaml does not publish {name}")

    def test_compose_publishes_no_port_the_check_does_not_move(self) -> None:
        compose = (ROOT / "compose.yaml").read_text()
        for line in compose.splitlines():
            if line.strip().startswith('- "127.0.0.1:'):
                self.assertTrue(
                    any("${" + name in line for name in image_run.PORT_VARIABLES),
                    f"a port that the check leaves fixed: {line.strip()}",
                )


class MainTest(unittest.TestCase):
    def test_wrong_usage_returns_two(self) -> None:
        self.assertEqual(image_run.main(["image_run.py"]), 2)


if __name__ == "__main__":
    unittest.main()
