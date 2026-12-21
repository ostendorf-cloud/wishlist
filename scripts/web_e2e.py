# SPDX-License-Identifier: Apache-2.0
"""Runs the browser tests of the static build on free ports.

Picks a free port for the mock API and one for the static app server, hands them to
Playwright in `E2E_API_PORT` and `E2E_APP_PORT`, and runs the suite. With `--landing` it runs
the suite of the landing page instead, on one free port in `E2E_LANDING_PORT`. Two runs on one
host do not collide. A short race between picking and binding a port stays.

Usage:
    python scripts/web_e2e.py [--landing] [playwright arguments]
"""

from __future__ import annotations

import os
import subprocess
import sys
from collections.abc import Callable, Mapping

from image_run import free_port


def e2e_env(base: Mapping[str, str], pick: Callable[[], int] = free_port) -> dict[str, str]:
    """Returns a copy of base with two different free ports for the mock API and the app."""
    api = pick()
    app = pick()
    while app == api:
        app = pick()
    return {**base, "E2E_API_PORT": str(api), "E2E_APP_PORT": str(app)}


def landing_env(base: Mapping[str, str], pick: Callable[[], int] = free_port) -> dict[str, str]:
    """Returns a copy of base with a free port for the static server of the landing page."""
    return {**base, "E2E_LANDING_PORT": str(pick())}


def main(argv: list[str]) -> int:
    arguments = argv[1:]
    if arguments[:1] == ["--landing"]:
        env = landing_env(os.environ)
        print(f"landing e2e: landing page on port {env['E2E_LANDING_PORT']}", flush=True)
        workspace, arguments = "@wishlist/landing", arguments[1:]
    else:
        env = e2e_env(os.environ)
        api, app = env["E2E_API_PORT"], env["E2E_APP_PORT"]
        print(f"web e2e: mock API on port {api}, app on port {app}", flush=True)
        workspace = "@wishlist/app"
    command = ["pnpm", "--filter", workspace, "exec", "playwright", "test", *arguments]
    return subprocess.run(command, check=False, env=env).returncode


if __name__ == "__main__":
    sys.exit(main(sys.argv))
