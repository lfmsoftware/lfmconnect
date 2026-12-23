#!/usr/bin/python3 -I
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
"""Tests server/lfm-backup with a stand-in for docker."""
import contextlib
import importlib.machinery
import importlib.util
import io
import json
import os
import pathlib
import signal
import subprocess
import sys
import tarfile
import tempfile
import unittest
from collections import namedtuple
from unittest import mock

sys.dont_write_bytecode = True
SCRIPT = pathlib.Path(__file__).resolve().parent / "server/lfm-backup"

# Answers like docker. The images and the container are described in state.json.
DOCKER = """#!/usr/bin/python3 -I
import json, pathlib, sys
file = pathlib.Path(__file__).with_name("state.json")
state = json.loads(file.read_text())
args = sys.argv[1:]
with open(pathlib.Path(__file__).with_name("calls"), "a") as f:
    f.write(args[0] + "\\n")
def image(name):
    for tag, i in state["images"].items():
        if name in (tag, i):
            return i
    sys.exit("No such image")
c = state["container"]
if args[:2] == ["container", "inspect"]:
    if c is None:
        sys.exit("Error: No such container: lfm-control")
    print(json.dumps([c]))
elif args[:2] == ["image", "inspect"]:
    print(json.dumps([{"Id": image(args[2]), "Size": 1000}]))
elif args[:2] == ["image", "save"]:
    if state.get("save fails"):
        sys.exit("no")
    print("program", image(args[2]))
elif args[0] == "run":
    print("lfm-control", image(args[-2]).removeprefix("id-"), "(commit x)")
elif args[0] in ("pause", "unpause"):
    c["State"]["Paused"] = args[0] == "pause"
    file.write_text(json.dumps(state))
"""


class BackupTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.dir = pathlib.Path(folder.name)
        loader = importlib.machinery.SourceFileLoader("backup", str(SCRIPT))
        self.mod = importlib.util.module_from_spec(importlib.util.spec_from_loader("backup", loader))
        loader.exec_module(self.mod)
        self.mod.ROOT = self.dir / "root"
        self.mod.STORE = self.dir / "store"
        self.mod.SPARE = 0
        self.mod.STORE.mkdir()
        self.data = self.mod.ROOT / self.mod.DATA
        self.data.mkdir(parents=True)
        (self.data / "control.key").write_text("key")
        (self.mod.ROOT / "etc/lfmconnect").mkdir(parents=True)
        self.configure("v1")

        tools = self.dir / "bin"
        tools.mkdir()
        (tools / "docker").write_text(DOCKER)
        (tools / "docker").chmod(0o755)
        self.enterContext(mock.patch.dict(os.environ, PATH=f"{tools}:{os.environ['PATH']}"))
        self.tools = tools
        self.docker(images={"v1": "id-v1", "v2": "id-v2"}, container=self.running("v1"))

    def running(self, name):
        return {"Image": "id-" + name, "Config": {"Image": name}, "State": {"Running": True, "Paused": False}}

    def configure(self, image):
        (self.mod.ROOT / self.mod.SETTINGS).write_text(f"LFM_NAME=cn1\nLFM_IMAGE={image}\n")

    def docker(self, **changes):
        file = self.tools / "state.json"
        state = json.loads(file.read_text()) if file.exists() else {}
        file.write_text(json.dumps(state | changes))

    def paused(self):
        return json.loads((self.tools / "state.json").read_text())["container"]["State"]["Paused"]

    def backup(self):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            self.mod.make_backup()
        return out.getvalue()

    def report(self):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            well = self.mod.report()
        return well, out.getvalue()

    def folders(self):
        return sorted(p for p in self.mod.STORE.iterdir() if not p.name.startswith("."))

    def older(self, count):
        """Makes backups that look older, one for each year before 2020."""
        for i in range(count):
            self.backup()
            self.folders()[-1].rename(self.mod.STORE / f"{2020 - count + i}0101-000000-v1")

    def test_contents(self):
        self.backup()
        [folder] = self.folders()
        self.assertTrue(folder.name.endswith("-v1"))
        with tarfile.open(folder / "files.tar.gz") as tar:
            self.assertEqual(tar.extractfile("var/lib/lfmconnect/control.key").read(), b"key")
            self.assertIn("etc/lfmconnect/control.env", tar.getnames())
        subprocess.run(["sha256sum", "-c", "--quiet", "SHA256SUMS"], cwd=folder, check=True)
        self.assertFalse(self.paused())
        self.assertEqual((self.tools / "calls").read_text().split().count("pause"), 1)

    def test_keeps_ten_and_shares_the_program(self):
        self.older(10)
        self.assertEqual(len(self.folders()), 10)
        note = self.mod.STORE / "my-notes"
        note.mkdir()
        self.backup()
        backups = [p for p in self.folders() if p != note]
        self.assertEqual(len(backups), 10)
        self.assertNotIn("20100101-000000-v1", [p.name for p in backups])
        self.assertEqual((backups[0] / "image.tar.gz").stat().st_nlink, 10)
        self.assertTrue(self.report()[0])

    def test_a_new_backup_stays_even_if_the_clock_was_set_back(self):
        for year in range(2090, 2100):
            self.backup()
            next(p for p in self.folders() if p.name < "2089").rename(self.mod.STORE / f"{year}0101-000000-v1")
        self.backup()
        names = [p.name for p in self.folders()]
        self.assertEqual(len(names), 10)
        self.assertLess(names[0], "2089")
        self.assertNotIn("20900101-000000-v1", names)

    def test_damage_is_reported_and_not_copied(self):
        self.older(1)
        [old] = self.folders()
        (old / "image.tar.gz").write_text("broken")
        well, text = self.report()
        self.assertFalse(well)
        self.assertIn("DAMAGED: image.tar.gz has changed", text)
        self.backup()
        self.assertEqual((self.folders()[1] / "image.tar.gz").stat().st_nlink, 1)
        (old / "SHA256SUMS").unlink()
        self.assertIn("SHA256SUMS is missing", self.report()[1])

    def test_a_failed_backup_deletes_nothing(self):
        self.older(10)
        before = self.folders()
        self.docker(**{"save fails": True, "images": {"v2": "id-v2"}, "container": self.running("v2")})
        with self.assertRaises(RuntimeError), contextlib.redirect_stderr(io.StringIO()):
            self.backup()
        self.assertEqual(self.folders(), before)

    def test_full_disk(self):
        self.mod.SPARE = 500
        usage = namedtuple("usage", "free")(10)
        with mock.patch.object(self.mod.shutil, "disk_usage", return_value=usage):
            with self.assertRaisesRegex(RuntimeError, "not enough disk space"):
                self.backup()
        self.assertEqual(self.folders(), [])

    def test_the_running_version_is_saved(self):
        self.configure("v2")
        self.assertIn("control.env asks for v2, but v1 is running", self.backup())
        self.assertTrue(self.folders()[0].name.endswith("-v1"))
        # The name was given to a newer version that has not been started.
        self.docker(images={"v1": "id-v2", "old": "id-v1"})
        self.assertIn("downloaded but not started", self.backup())

    def test_a_stopped_control_node(self):
        self.docker(container=None)
        self.assertNotIn("held still", self.backup())
        self.assertNotIn("pause", (self.tools / "calls").read_text())

    def test_the_control_node_runs_again_after_a_failure(self):
        with self.assertRaises(OSError), self.mod.held_still():
            self.assertTrue(self.paused())
            raise OSError
        self.assertFalse(self.paused())
        old = signal.signal(signal.SIGHUP, self.mod.stop)
        self.addCleanup(signal.signal, signal.SIGHUP, old)
        with self.assertRaises(SystemExit), self.mod.held_still():
            os.kill(os.getpid(), signal.SIGHUP)
        self.assertFalse(self.paused())

    def test_an_empty_store(self):
        self.assertEqual(self.report(), (False, f"There are no backups in {self.mod.STORE}.\n"))


if __name__ == "__main__":
    unittest.main()
