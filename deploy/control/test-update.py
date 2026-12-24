#!/usr/bin/python3 -I
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
"""Tests server/lfm-update with stand-ins for the commands that it runs."""
import os
import pathlib
import subprocess
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).resolve().parent / "server/lfm-update"
REPO = "ghcr.io/lfmsoftware/lfm-control"

# Each stand-in writes down its call. A file "NAME fails" makes it fail.
STAND_IN = """#!/bin/sh
here=$(dirname "$0")
name=$(basename "$0")
echo "$name $*" >>"$here/calls"
[ ! -e "$here/$name fails" ] || exit 1
"""
DOCKER = STAND_IN + """
[ "$1" != pull ] || [ ! -e "$here/pull fails" ] || exit 1
[ "$1 $2" != "container inspect" ] || {
	[ ! -e "$here/crashes" ] || { echo x >>"$here/count"; wc -l <"$here/count"; exit; }
	echo same-id
}
"""


class UpdateTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.dir = pathlib.Path(folder.name)
        self.bin = self.dir / "bin"
        self.etc = self.dir / "etc"
        self.data = self.dir / "data"
        for d in (self.bin, self.etc, self.data):
            d.mkdir()
        for name in ("systemctl", "lfm-backup", "lfm-token-check", "sleep"):
            self.command(name, STAND_IN)
        self.command("docker", DOCKER)
        self.command("id", "#!/bin/sh\necho 0\n")
        self.command("lfm-update", SCRIPT.read_text(encoding="utf-8")
                     .replace("/etc/lfmconnect", str(self.etc)).replace("/var/lib/lfmconnect", str(self.data)))
        (self.data / "lfmconnect.db").touch()
        self.env = self.etc / "control.env"
        self.configure(f"{REPO}:v0.7.2")

    def command(self, name, text):
        (self.bin / name).write_text(text, encoding="utf-8")
        (self.bin / name).chmod(0o755)

    def configure(self, image):
        self.env.write_text(f"# LFM_IMAGE=old\nLFM_NAME=cn1\nLFM_IMAGE={image}\nLFM_WEB_ADDR=:443\n")
        self.env.chmod(0o600)
        self.before = self.env.read_text()

    def run_update(self, *args):
        """Returns the exit status, the output, and the calls that change or fetch something."""
        (self.bin / "calls").unlink(missing_ok=True)
        r = subprocess.run([self.bin / "lfm-update", *args], capture_output=True, text=True,
                           env={"PATH": f"{self.bin}:/usr/bin:/bin"})
        file = self.bin / "calls"
        calls = file.read_text().splitlines() if file.exists() else []
        return r.returncode, r.stdout + r.stderr, [c for c in calls if not c.startswith(("sleep", "docker container"))]

    def assert_unchanged(self, calls):
        self.assertEqual(self.env.read_text(), self.before)
        self.assertNotIn("systemctl restart lfm-control", calls)

    def test_changes_the_version(self):
        for given in ("0.8.0", "v0.8.0"):
            self.configure(f"{REPO}:v0.7.2")
            status, out, calls = self.run_update(given)
            self.assertEqual(status, 0, out)
            self.assertEqual(calls, [f"docker pull {REPO}:v0.8.0", "lfm-backup ", "systemctl restart lfm-control",
                                     "docker image prune -f", "lfm-token-check "])
            self.assertEqual(self.env.read_text(), self.before.replace("v0.7.2", "v0.8.0"))
            self.assertEqual(self.env.stat().st_mode & 0o777, 0o600)

    def test_other_forms_of_the_line(self):
        for image, version, want in (
                (f"{REPO}:latest", "0.8.0", f"{REPO}:v0.8.0"),
                (f"{REPO}:v0.8.0", "latest", f"{REPO}:latest"),
                (REPO, "0.8.0", f"{REPO}:v0.8.0"),
                (f'"{REPO}:v0.7.2"', "0.8.0", f"{REPO}:v0.8.0"),
                (f"{REPO}:v0.7.2@sha256:12ab", "0.8.0", f"{REPO}:v0.8.0"),
                ("localhost:5000/lfm-control", "0.8.0", "localhost:5000/lfm-control:v0.8.0")):
            self.configure(image)
            self.assertEqual(self.run_update(version)[0], 0)
            self.assertIn(f"\nLFM_IMAGE={want}\n", self.env.read_text())

    def test_without_a_version(self):
        status, _, calls = self.run_update()
        self.assertEqual(status, 0)
        self.assertEqual(calls[0], "docker compose --env-file control.env pull")
        self.assertIn("systemctl restart lfm-control", calls)
        self.assertNotIn("lfm-backup ", calls)
        self.assertEqual(self.env.read_text(), self.before)

    def test_wrong_versions(self):
        for args in (["0.8"], [""], ["0.8.0#x"], ["0.8.0\n0.9.0"], ["--help"], ["0.8.0", "0.9.0"]):
            status, _, calls = self.run_update(*args)
            self.assertEqual((status, calls), (1, []), args)
            self.assert_unchanged(calls)

    def test_needs_root(self):
        self.command("id", "#!/bin/sh\necho 1000\n")
        status, out, calls = self.run_update("0.8.0")
        self.assertEqual((status, calls), (1, []))
        self.assertIn("sudo", out)

    def test_a_failed_download_changes_nothing(self):
        (self.bin / "pull fails").touch()
        status, out, calls = self.run_update("0.8.0")
        self.assertEqual(status, 1)
        self.assertIn("Nothing was changed", out)
        self.assertEqual(calls, [f"docker pull {REPO}:v0.8.0", "lfm-token-check "])
        self.assert_unchanged(calls)

    def test_a_failed_backup_changes_nothing(self):
        (self.bin / "lfm-backup fails").touch()
        status, _, calls = self.run_update("0.8.0")
        self.assertEqual(status, 1)
        self.assert_unchanged(calls)
        (self.bin / "lfm-backup").unlink()
        status, out, calls = self.run_update("0.8.0")
        self.assertEqual(status, 1)
        self.assertIn("lfm-server/install", out)
        self.assert_unchanged(calls)

    def test_a_new_server_needs_no_backup(self):
        (self.data / "lfmconnect.db").unlink()
        status, _, calls = self.run_update("0.8.0")
        self.assertEqual(status, 0)
        self.assertNotIn("lfm-backup ", calls)

    def test_a_missing_line(self):
        self.env.write_text("LFM_NAME=cn1\n")
        status, out, calls = self.run_update("0.8.0")
        self.assertEqual((status, calls), (1, []))
        self.assertIn("LFM_IMAGE= is missing", out)

    def test_a_version_that_does_not_stay_running(self):
        (self.bin / "crashes").touch()
        status, out, calls = self.run_update("0.8.0")
        self.assertEqual(status, 1)
        self.assertIn("does not stay running", out)
        self.assertNotIn("docker image prune -f", calls)


if __name__ == "__main__":
    unittest.main()
