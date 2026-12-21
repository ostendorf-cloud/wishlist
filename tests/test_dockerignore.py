# SPDX-License-Identifier: Apache-2.0
"""Tests that the build context lets through the build files that a Containerfile copies."""

import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def allowed(ignore: list[str]) -> set[str]:
    """The paths that .dockerignore re-includes with a leading `!`."""
    return {line[1:] for line in ignore if line.startswith("!")}


def copied_build_files(containerfile: str) -> list[str]:
    """The sources of the COPY lines that read from the build context below build/."""
    sources = []
    for line in containerfile.splitlines():
        parts = line.split()
        if len(parts) >= 3 and parts[0] == "COPY" and not parts[1].startswith("--"):
            sources += [part for part in parts[1:-1] if part.startswith("build/")]
    return sources


class DockerignoreTest(unittest.TestCase):
    def test_every_build_file_a_containerfile_copies_is_let_through(self) -> None:
        ignore = (ROOT / ".dockerignore").read_text().splitlines()
        let_through = allowed(ignore)
        missing = []
        for containerfile in sorted((ROOT / "build").glob("*/Containerfile")):
            for source in copied_build_files(containerfile.read_text()):
                if source not in let_through:
                    missing.append(f"{containerfile.relative_to(ROOT)}: {source}")
        self.assertEqual(missing, [])

    def test_the_reader_finds_a_copy_from_the_context_only(self) -> None:
        text = "COPY build/a/x.yaml /x.yaml\nCOPY --from=site /src/out /public\nCOPY apps ./apps\n"
        self.assertEqual(copied_build_files(text), ["build/a/x.yaml"])

    def test_the_reader_ignores_comments_and_other_instructions(self) -> None:
        text = "# COPY build/a/x.yaml /x.yaml\nRUN echo build/a/x.yaml\n"
        self.assertEqual(copied_build_files(text), [])


if __name__ == "__main__":
    unittest.main()
