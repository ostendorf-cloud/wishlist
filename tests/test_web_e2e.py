# SPDX-License-Identifier: Apache-2.0
"""Tests of the ports of the browser tests."""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import web_e2e  # noqa: E402


def picker(*ports: int):
    values = iter(ports)
    return lambda: next(values)


class E2eEnvTest(unittest.TestCase):
    def test_sets_both_ports_and_keeps_base(self) -> None:
        base = {"PATH": "/bin", "HOME": "/home/x"}
        env = web_e2e.e2e_env(base, picker(5001, 5002))
        self.assertEqual(env["E2E_API_PORT"], "5001")
        self.assertEqual(env["E2E_APP_PORT"], "5002")
        self.assertEqual(env["PATH"], "/bin")
        self.assertEqual(env["HOME"], "/home/x")

    def test_does_not_change_base(self) -> None:
        base = {"PATH": "/bin"}
        web_e2e.e2e_env(base, picker(5001, 5002))
        self.assertEqual(base, {"PATH": "/bin"})

    def test_ports_differ_when_pick_repeats(self) -> None:
        env = web_e2e.e2e_env({}, picker(5001, 5001, 5001, 5003))
        self.assertEqual(env["E2E_API_PORT"], "5001")
        self.assertEqual(env["E2E_APP_PORT"], "5003")


class LandingEnvTest(unittest.TestCase):
    def test_sets_the_port_of_the_landing_page_and_keeps_base(self) -> None:
        base = {"PATH": "/bin"}
        env = web_e2e.landing_env(base, picker(5005))
        self.assertEqual(env, {"PATH": "/bin", "E2E_LANDING_PORT": "5005"})
        self.assertEqual(base, {"PATH": "/bin"})


if __name__ == "__main__":
    unittest.main()
