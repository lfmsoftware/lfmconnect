# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

"""What check.py and pdf.py both need: the pairs of pages and their texts."""

import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parents[3]
FI = ROOT / 'docs/fi'


def pairs():
    """Yields each Finnish page with the English one that it comes from."""
    for page in sorted(FI.rglob('*.md')):
        if page != FI / 'README.md':  # only in Finnish
            yield page, ROOT / 'docs' / page.relative_to(FI)
    for page in sorted(ROOT.rglob('*.fi.md')):
        if 'node_modules' not in page.parts:
            yield page, page.with_name(page.name.replace('.fi.md', '.md'))


def version(text):
    """Returns the version number under the heading, or None."""
    m = re.search(r'^Versio(?:n)? (\d+\.\d+)([a-z]?) · ', text, re.M)
    return m and m[1]


def without_language_link(text):
    return re.sub(r'^(?:\*\*English\*\*|\[English\]).*\|.*\n+', '', text, flags=re.M)
