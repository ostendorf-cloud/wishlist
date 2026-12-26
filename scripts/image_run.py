# SPDX-License-Identifier: Apache-2.0
"""Starts the built image the way it ships and waits until it is healthy.

Runs the Compose profile `app` in a project of its own on free ports, waits
until the health checks of the api, app, docs and landing images succeed inside their
containers, until `/readyz` answers on the metrics port and until the app answers
`/healthz`, `/config.json` and `/en-US/login` with its security headers, until the
documentation site answers its pages, until the landing page answers both languages with the
addresses of the settings in its HTML and a 404 for an unknown path, and until Chromium loads
the login page, the documentation and the landing page without a policy violation. Then it
stops everything and removes the volumes. It runs next to `task dev` and `task up`.

Usage:
    python scripts/image_run.py "<compose command>"
"""

from __future__ import annotations

import json
import os
import shlex
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections.abc import Callable
from dataclasses import dataclass, field

TIMEOUT_SECONDS = 180.0
INTERVAL_SECONDS = 2.0


def compose_command(compose: str, project: str) -> list[str]:
    """Returns the Compose command with the project and the profile of the check."""
    return [*shlex.split(compose), "--project-name", project, "--profile", "app"]


def free_port() -> int:
    """Asks the system for a port nothing listens on."""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


# The ports that compose.yaml publishes, by the name of their variable. The check gives each of them
# a free port, so it runs next to `task dev` and `task up`.
PORT_VARIABLES = (
    "API_PORT",
    "APP_PORT",
    "DOCS_PORT",
    "LANDING_PORT",
    "METRICS_PORT",
    "POSTGRES_PORT",
    "S3_PORT",
)


def free_ports(pick: Callable[[], int] = free_port) -> dict[str, int]:
    """Returns a free port for every published port of compose.yaml, by variable name."""
    return {name: pick() for name in PORT_VARIABLES}


def wait_until(
    check: Callable[[], bool],
    timeout: float,
    interval: float,
    clock: Callable[[], float] = time.monotonic,
    sleep: Callable[[float], None] = time.sleep,
) -> bool:
    """Calls check until it returns True or the timeout passed."""
    deadline = clock() + timeout
    while True:
        if check():
            return True
        if clock() >= deadline:
            return False
        sleep(interval)


# What an answer of the app has to show: (header, a part of its value).
APP_HEADERS = (
    ("Content-Security-Policy", "script-src 'self'"),
    ("Content-Security-Policy", "frame-ancestors 'none'"),
    ("X-Content-Type-Options", "nosniff"),
    ("Referrer-Policy", "same-origin"),
    ("Cross-Origin-Opener-Policy", "same-origin"),
)

Fetch = Callable[[str], tuple[int, dict[str, str], str]]


def app_problems(fetch: Fetch, api_url: str) -> list[str]:
    """Calls the app and returns what is wrong with its answers, empty when all is well."""
    problems: list[str] = []
    for path, body_part in (
        ("/healthz", '"ok"'),
        ("/config.json", api_url),
        ("/en-US/login", "__nuxt"),
    ):
        try:
            status, headers, body = fetch(path)
        except OSError as error:
            problems.append(f"{path}: {error}")
            continue
        lowered = {key.lower(): value for key, value in headers.items()}
        if status != 200:
            problems.append(f"{path}: status {status}")
        if body_part not in body:
            problems.append(f"{path}: the body lacks {body_part}")
        for name, part in APP_HEADERS:
            if part not in lowered.get(name.lower(), ""):
                problems.append(f"{path}: the header {name} lacks {part}")
        csp = lowered.get("content-security-policy", "")
        if "unsafe-inline" in csp or "unsafe-eval" in csp:
            problems.append(f"{path}: the policy allows unsafe code")
    return problems


# What an answer of the documentation site has to show: (path, status, a part of the body).
DOCS_PAGES = (
    ("/healthz", 200, '"ok"'),
    # The root leads to a language, and a language to the first page. The prerendered page names
    # the target in its refresh and its link.
    ("/", 200, "en-US/"),
    ("/en-US", 200, "/en-US/getting-started/what-is-wishlist"),
    ("/de-DE", 200, "/de-DE/getting-started/what-is-wishlist"),
    ("/en-US/guides/share-a-guest-link", 200, "guest link"),
    ("/llms.txt", 200, "wishlist"),
    ("/no-such-page", 404, ""),
)
DOCS_HEADERS = (
    ("Content-Security-Policy", "script-src 'self' 'wasm-unsafe-eval'"),
    ("Content-Security-Policy", "frame-ancestors 'none'"),
    ("X-Content-Type-Options", "nosniff"),
    ("Referrer-Policy", "same-origin"),
    ("Cross-Origin-Opener-Policy", "same-origin"),
)


# The settings of the running images that the check sets. The browser scripts read the two legal
# addresses from the same environment variables.
LEGAL_SETTINGS = {
    "imprint_url": "https://legal.example.test/imprint",
    "privacy_url": "https://legal.example.test/privacy",
}


# What an answer of the landing page has to show. static-server serves it in the mode site: an
# unknown path, an old guest link among them, answers 404 and is no redirect.
LANDING_PAGES = (
    ("/healthz", 200, '"ok"'),
    # The addresses without a language hold a script that reads the stored choice.
    ("/", 200, "ui-locale"),
    ("/imprint/", 200, "ui-locale"),
    ("/privacy/", 200, "ui-locale"),
    ("/en-US/", 200, "Wish lists where gifts stay a surprise."),
    ("/de-DE/", 200, "Wunschlisten, bei denen Geschenke eine Überraschung bleiben."),
    ("/en-US/imprint/", 200, "Imprint"),
    ("/de-DE/imprint/", 200, "Impressum"),
    ("/en-US/privacy/", 200, "Privacy policy"),
    ("/de-DE/privacy/", 200, "Datenschutzerklärung"),
    ("/robots.txt", 200, "Sitemap:"),
    ("/sitemap.xml", 200, "<urlset"),
    ("/s/some-token", 404, ""),
    ("/no-such-page", 404, ""),
)

# The settings of the running landing image that the check sets, besides the legal addresses.
LANDING_SETTINGS = {
    **LEGAL_SETTINGS,
    "repository_url": "https://git.example.test/org/wishlist",
}


# The operator and the blocks of the privacy page that the check gives the landing image, by the
# variable of compose.yaml. The values are invented.
OPERATOR_SETTINGS = {
    "OPERATOR_NAME": "Example Operator",
    "OPERATOR_STREET": "Example Street 1",
    "OPERATOR_POSTAL_CODE": "12345",
    "OPERATOR_CITY": "Example City",
    "OPERATOR_EMAIL": "legal@example.com",
    "PRIVACY_SELF_HOSTING": "true",
    "PRIVACY_CLOUDFLARE": "true",
}


class NoRedirect(urllib.request.HTTPRedirectHandler):
    """Does not follow a redirect, so the answer with its status reaches the caller."""

    def redirect_request(self, *args: object, **kwargs: object) -> None:
        return None


def settings_problems(fetch: Fetch, path: str, want: dict[str, str]) -> list[str]:
    """Reads the generated settings file of an image and compares it with what the check set."""
    try:
        status, headers, body = fetch(path)
    except OSError as error:
        return [f"{path}: {error}"]
    problems: list[str] = []
    if status != 200:
        problems.append(f"{path}: status {status}")
    lowered = {key.lower(): value for key, value in headers.items()}
    if lowered.get("cache-control") != "no-cache":
        problems.append(f"{path}: Cache-Control is not no-cache")
    try:
        got = json.loads(body)
    except ValueError:
        return [*problems, f"{path}: the body is no JSON"]
    for key, value in want.items():
        if got.get(key) != value:
            problems.append(f"{path}: {key} is {got.get(key)!r}, want {value!r}")
    return problems


def docs_problems(fetch: Fetch) -> list[str]:
    """Calls the documentation site and returns what is wrong with its answers.

    The fetch function returns the status of an error answer too. The site has to answer
    an unknown page with 404 and has to keep unsafe-inline and unsafe-eval out of its policy.
    WebAssembly is allowed for the search, through 'wasm-unsafe-eval'.
    """
    problems: list[str] = []
    for path, want_status, body_part in DOCS_PAGES:
        try:
            status, headers, body = fetch(path)
        except OSError as error:
            problems.append(f"{path}: {error}")
            continue
        lowered = {key.lower(): value for key, value in headers.items()}
        if status != want_status:
            problems.append(f"{path}: status {status}, want {want_status}")
        if body_part not in body:
            problems.append(f"{path}: the body lacks {body_part}")
        for name, part in DOCS_HEADERS:
            if part not in lowered.get(name.lower(), ""):
                problems.append(f"{path}: the header {name} lacks {part}")
        csp = lowered.get("content-security-policy", "").replace("'wasm-unsafe-eval'", "")
        if "unsafe-inline" in csp or "unsafe-eval" in csp:
            problems.append(f"{path}: the policy allows unsafe code")
    return problems


def landing_problems(fetch: Fetch) -> list[str]:
    """Calls the landing page and returns what is wrong with its answers.

    The fetch function returns the status of an error answer too. The page runs its scripts from
    files only, so its policy has no unsafe-inline and no unsafe-eval.
    """
    problems: list[str] = []
    for path, want_status, body_part in LANDING_PAGES:
        try:
            status, headers, body = fetch(path)
        except OSError as error:
            problems.append(f"{path}: {error}")
            continue
        lowered = {key.lower(): value for key, value in headers.items()}
        if status != want_status:
            problems.append(f"{path}: status {status}, want {want_status}")
        if body_part not in body:
            problems.append(f"{path}: the body lacks {body_part}")
        for name, part in APP_HEADERS:
            if part not in lowered.get(name.lower(), ""):
                problems.append(f"{path}: the header {name} lacks {part}")
        csp = lowered.get("content-security-policy", "")
        if "unsafe-inline" in csp or "unsafe-eval" in csp:
            problems.append(f"{path}: the policy allows unsafe code")
    return problems


def page_problems(fetch: Fetch, path: str, parts: list[str], absent: list[str]) -> list[str]:
    """Reads a page of a site and looks for the settings static-server wrote into it.

    The page has to hold every text in parts and none in absent. No placeholder of
    static-server may be left.
    """
    try:
        status, _headers, body = fetch(path)
    except OSError as error:
        return [f"{path}: {error}"]
    problems = [] if status == 200 else [f"{path}: status {status}"]
    problems += [f"{path}: the body lacks {part}" for part in parts if part not in body]
    problems += [f"{path}: the body has {part}" for part in absent if part in body]
    if "__ss_" in body:
        problems.append(f"{path}: a placeholder is left in the body")
    return problems


@dataclass
class Steps:
    """What the check does to the outside world, replaceable in a test."""

    up: Callable[[], int]
    healthy: Callable[[], bool]
    ready: Callable[[], bool]
    logs: Callable[[], None]
    down: Callable[[], None]
    # Loads the app in a browser. True when it saw no policy violation.
    browser: Callable[[], bool] = field(default=lambda: True)
    # The documentation site answers its pages as it should.
    docs_ready: Callable[[], bool] = field(default=lambda: True)
    # Loads the documentation site in a browser. True when it saw no policy violation.
    docs_browser: Callable[[], bool] = field(default=lambda: True)
    # The landing page answers as it should, and loads in a browser without a policy violation.
    landing_ready: Callable[[], bool] = field(default=lambda: True)
    landing_browser: Callable[[], bool] = field(default=lambda: True)


def check_image(
    steps: Steps,
    timeout: float = TIMEOUT_SECONDS,
    interval: float = INTERVAL_SECONDS,
    clock: Callable[[], float] = time.monotonic,
    sleep: Callable[[float], None] = time.sleep,
) -> int:
    """Runs the steps and always stops the project. Returns the exit code."""
    try:
        if steps.up() != 0:
            print("image_run: compose up failed", file=sys.stderr)
            steps.logs()
            return 1
        healthy = wait_until(steps.healthy, timeout, interval, clock, sleep)
        if not healthy or not wait_until(steps.ready, timeout, interval, clock, sleep):
            print("image_run: the server did not become healthy", file=sys.stderr)
            steps.logs()
            return 1
        if not wait_until(steps.docs_ready, timeout, interval, clock, sleep):
            print("image_run: the documentation site did not answer as it should", file=sys.stderr)
            steps.logs()
            return 1
        if not wait_until(steps.landing_ready, timeout, interval, clock, sleep):
            print("image_run: the landing page did not answer as it should", file=sys.stderr)
            steps.logs()
            return 1
        if not steps.browser():
            print("image_run: the browser found a problem with the app", file=sys.stderr)
            steps.logs()
            return 1
        if not steps.docs_browser():
            print(
                "image_run: the browser found a problem with the documentation site",
                file=sys.stderr,
            )
            steps.logs()
            return 1
        if not steps.landing_browser():
            print("image_run: the browser found a problem with the landing page", file=sys.stderr)
            steps.logs()
            return 1
        print("image_run: the image is healthy and ready")
        return 0
    finally:
        steps.down()


def real_steps(compose: str) -> Steps:
    """The steps against a real container engine, on free ports."""
    base = compose_command(compose, f"wishlist-image-run-{os.getpid()}")
    ports = free_ports()
    api_port, app_port, metrics_port = ports["API_PORT"], ports["APP_PORT"], ports["METRICS_PORT"]
    docs_port, landing_port = ports["DOCS_PORT"], ports["LANDING_PORT"]
    env = {
        **os.environ,
        **{name: str(port) for name, port in ports.items()},
        # The settings of the running app image. The browser script expects the links they make.
        "IMPRINT_URL": LEGAL_SETTINGS["imprint_url"],
        "PRIVACY_URL": LEGAL_SETTINGS["privacy_url"],
        "REPOSITORY_URL": LANDING_SETTINGS["repository_url"],
        **OPERATOR_SETTINGS,
    }
    ready_url = f"http://127.0.0.1:{metrics_port}/readyz"
    api_url = f"http://localhost:{api_port}"

    def run(arguments: list[str]) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [*base, *arguments], check=False, capture_output=True, text=True, env=env
        )

    def fetch_app(path: str) -> tuple[int, dict[str, str], str]:
        with urllib.request.urlopen(  # noqa: S310
            f"http://127.0.0.1:{app_port}{path}", timeout=3
        ) as response:
            return response.status, dict(response.headers), response.read().decode()

    def fetch_docs(path: str) -> tuple[int, dict[str, str], str]:
        try:
            with urllib.request.urlopen(  # noqa: S310
                f"http://127.0.0.1:{docs_port}{path}", timeout=3
            ) as response:
                return response.status, dict(response.headers), response.read().decode()
        except urllib.error.HTTPError as error:
            return error.code, dict(error.headers), error.read().decode()

    def docs_ready() -> bool:
        problems = [
            *docs_problems(fetch_docs),
            *page_problems(
                fetch_docs,
                "/en-US/guides/share-a-guest-link",
                list(LEGAL_SETTINGS.values()),
                ["site-config.json"],
            ),
        ]
        for problem in problems:
            print(f"image_run: {problem}", file=sys.stderr)
        return not problems

    def docs_browser() -> bool:
        # Chromium loads the site, searches it and reports policy violations and other origins.
        command = [
            "pnpm", "--filter", "@wishlist/docs", "exec",
            "node", "scripts/image-csp.ts", f"http://localhost:{docs_port}",
        ]  # fmt: skip
        return subprocess.run(command, check=False, env=env).returncode == 0

    # A redirect is an answer of its own: the pages of the landing page are named by the address
    # that answers 200, so the fetch must not follow one.
    landing_opener = urllib.request.build_opener(NoRedirect)

    def fetch_landing(path: str) -> tuple[int, dict[str, str], str]:
        try:
            with landing_opener.open(  # noqa: S310
                f"http://127.0.0.1:{landing_port}{path}", timeout=3
            ) as response:
                return response.status, dict(response.headers), response.read().decode()
        except urllib.error.HTTPError as error:
            return error.code, dict(error.headers), error.read().decode()

    def landing_ready() -> bool:
        # The file server writes the settings into the page: the links are in the HTML. The
        # button to the app names the app of this run.
        problems = [
            *landing_problems(fetch_landing),
            *page_problems(
                fetch_landing,
                "/en-US/",
                [*LANDING_SETTINGS.values(), f"http://localhost:{app_port}"],
                [],
            ),
            *page_problems(
                fetch_landing, "/de-DE/imprint/", [OPERATOR_SETTINGS["OPERATOR_NAME"]], []
            ),
        ]
        for problem in problems:
            print(f"image_run: {problem}", file=sys.stderr)
        return not problems

    def landing_browser() -> bool:
        # Chromium loads both languages, switches the language and the theme, and reports policy
        # violations and requests to other origins.
        command = [
            "pnpm", "--filter", "@wishlist/landing", "exec",
            "node", "scripts/image-csp.ts", f"http://localhost:{landing_port}",
        ]  # fmt: skip
        landing_env = {**env, "APP_URL": f"http://localhost:{app_port}"}
        return subprocess.run(command, check=False, env=landing_env).returncode == 0

    def host_ready() -> bool:
        try:
            with urllib.request.urlopen(ready_url, timeout=3) as response:  # noqa: S310
                if response.status != 200:
                    return False
        except OSError:
            return False
        problems = [
            *app_problems(fetch_app, api_url),
            *settings_problems(fetch_app, "/config.json", LEGAL_SETTINGS),
        ]
        for problem in problems:
            print(f"image_run: {problem}", file=sys.stderr)
        return not problems

    def browser() -> bool:
        # Chromium loads the login page and reports policy violations and console errors.
        command = [
            "pnpm", "--filter", "@wishlist/app", "exec",
            "node", "e2e/image-csp.ts", f"http://localhost:{app_port}",
        ]  # fmt: skip
        return subprocess.run(command, check=False, env=env).returncode == 0

    return Steps(
        up=lambda: (
            subprocess.run([*base, "up", "--build", "--detach"], check=False, env=env).returncode
        ),
        # The health check of the image, run inside the container.
        healthy=lambda: (
            run(["exec", "-T", "api", "/server", "healthcheck"]).returncode == 0
            and run(["exec", "-T", "app", "/static-server", "healthcheck"]).returncode == 0
            and run(["exec", "-T", "docs", "/static-server", "healthcheck"]).returncode == 0
            and run(["exec", "-T", "landing", "/static-server", "healthcheck"]).returncode == 0
        ),
        ready=host_ready,
        docs_ready=docs_ready,
        browser=browser,
        docs_browser=docs_browser,
        landing_ready=landing_ready,
        landing_browser=landing_browser,
        logs=lambda: subprocess.run([*base, "logs"], check=False, env=env),
        down=lambda: subprocess.run([*base, "down", "--volumes"], check=False, env=env),
    )


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print("usage: image_run.py <compose command>", file=sys.stderr)
        return 2
    return check_image(real_steps(argv[1]))


if __name__ == "__main__":
    sys.exit(main(sys.argv))
