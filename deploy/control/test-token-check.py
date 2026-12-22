#!/usr/bin/python3 -I
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
"""Tests server/lfm-token-check without asking GitHub."""
import base64
import contextlib
import importlib.machinery
import importlib.util
import io
import json
import pathlib
import sys
import tempfile
import unittest
from datetime import datetime, timedelta, timezone

sys.dont_write_bytecode = True
SCRIPT = pathlib.Path(__file__).resolve().parent / "server/lfm-token-check"
TOKEN = "not-a-real-token"


def load():
    loader = importlib.machinery.SourceFileLoader("check", str(SCRIPT))
    module = importlib.util.module_from_spec(importlib.util.spec_from_loader("check", loader))
    loader.exec_module(module)
    return module


class TokenCheck(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.dir = pathlib.Path(folder.name)
        self.check = load()
        self.check.DOCKER_CONFIG = str(self.dir / "config.json")
        self.check.RESULT = str(self.dir / "download-token.json")
        self.check.become_container_user = lambda: None
        self.sign_in({"ghcr.io": {"auth": base64.b64encode(f"anna:{TOKEN}".encode()).decode()}})

    def sign_in(self, auths):
        (self.dir / "config.json").write_text(json.dumps({"auths": auths}))

    def run_check(self, status=200, header=None, error=None):
        def ask(token):
            self.assertEqual(token, TOKEN)
            if error:
                raise error
            return status, header
        self.check.ask_github = ask
        out = io.StringIO()
        try:
            with contextlib.redirect_stdout(out):
                self.check.main()
        except SystemExit as e:
            return str(e.code)
        self.assertNotIn(TOKEN, out.getvalue())
        return out.getvalue()

    def result(self):
        path = self.dir / "download-token.json"
        return json.loads(path.read_text()) if path.exists() else None

    def header(self, **left):
        return (datetime.now(timezone.utc) + timedelta(**left)).strftime("%Y-%m-%d %H:%M:%S UTC")

    def test_warns_only_in_the_last_week(self):
        self.assertNotIn("WARNING", self.run_check(header=self.header(days=8)))
        self.assertIn("expires", self.result())
        self.assertIn("WARNING", self.run_check(header=self.header(days=6)))

    def test_reads_both_forms_of_the_date(self):
        want = datetime(2026, 12, 31, 22, 0, tzinfo=timezone.utc)
        for text in ("2026-12-31 22:00:00 UTC", "2027-01-01 00:00:00 +0200"):
            self.assertEqual(self.check.parse_expiry(text), want)

    def test_expired_token(self):
        self.assertIn("WARNING", self.run_check(status=401))
        self.assertEqual(self.result(), {"refused": True})

    def test_token_without_an_end_date(self):
        self.assertNotIn("WARNING", self.run_check())
        self.assertEqual(self.result(), {})

    def test_server_without_a_token(self):
        self.run_check(status=401)
        self.sign_in({})
        self.assertNotIn("WARNING", self.run_check())
        self.assertIsNone(self.result())
        (self.dir / "config.json").unlink()
        self.assertNotIn("WARNING", self.run_check())

    def test_no_clear_answer_keeps_the_earlier_one(self):
        self.run_check(header=self.header(days=3))
        before = self.result()
        for answer in ({"error": OSError("no network")}, {"status": 503}, {"header": "soon"}):
            self.assertNotIn("WARNING", self.run_check(**answer))
            self.assertEqual(self.result(), before)


if __name__ == "__main__":
    unittest.main()
