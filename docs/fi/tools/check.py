#!/usr/bin/env python3
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

"""Compares the Finnish pages with the English ones, which are the masters.

It lists the pages that are behind, and what differs in the headings, tables,
lists, commands and links of the others. A difference is not always a mistake:
an example name may be translated. It fails if a link leads nowhere.
"""

import collections
import re
import subprocess
import sys
import urllib.parse

sys.dont_write_bytecode = True  # no __pycache__ in the repository
from common import ROOT, pairs, version, without_language_link

FENCE = re.compile(r'^```.*?^```', re.S | re.M)


def behind(finnish, english, fi, en):
    """Says why the Finnish page is behind, or returns None."""
    if version(en):
        if version(fi) != version(en):
            return f'version {version(fi)}, English {version(en)}'
        return None
    m = re.search(r'tilanne (\d+)\.(\d+)\.(\d+)\.', fi)
    if not m:
        return None
    day = f'{m[3]}-{int(m[2]):02}-{int(m[1]):02}'
    changed = subprocess.run(['git', 'log', '-1', '--format=%cs', '--', english], cwd=ROOT,
                             capture_output=True, text=True, check=True).stdout.strip()
    return f'as of {day}, English changed {changed}' if changed > day else None


def shape(text):
    text = without_language_link(text)
    text = re.sub(r'^\*Suomennos .*\n+', '', text, flags=re.M)
    prose = FENCE.sub('', text)
    links = [x for x in re.findall(r'\]\(<?([^)>]+)', prose) if not x.startswith('#')]
    return {
        'headings': [len(h) for h in re.findall(r'^(#+) ', prose, re.M)],
        'table rows': [row.count('|') for row in prose.split('\n') if row.startswith('|')],
        'list items': len(re.findall(r'^\s*(?:-|\d+\.) ', prose, re.M)),
        'code blocks': FENCE.findall(text),
        'code words': collections.Counter(re.findall(r'`([^`\n]+)`', prose)),
        # Only the names, because the folders differ. PDFs have Finnish names.
        'links': collections.Counter(re.sub(r'\.fi\.md$', '.md', x.split('#')[0].rstrip('/').split('/')[-1])
                                     for x in links if not x.endswith('.pdf')),
        'inner links': len(re.findall(r'\]\(#', prose)),
        'paragraphs': len([p for p in re.split(r'\n\s*\n', prose) if p.strip()]),
    }


def differences(fi, en):
    a, b = shape(en), shape(fi)
    for what in a:
        if a[what] == b[what]:
            continue
        if isinstance(a[what], collections.Counter):
            yield f'{what}: only in English {list(a[what] - b[what])}, only in Finnish {list(b[what] - a[what])}'
        elif isinstance(a[what], list):
            other = [i + 1 for i, (x, y) in enumerate(zip(a[what], b[what])) if x != y]
            yield f'{what}: {len(a[what])} in English, {len(b[what])} in Finnish, different ones {other[:9]}'
        else:
            yield f'{what}: {a[what]} in English, {b[what]} in Finnish'


def anchors(path):
    """Returns the anchors that GitHub makes from the headings of a page."""
    found = collections.Counter()
    result = set()
    for heading in re.findall(r'^#+ (.+?)\s*$', FENCE.sub('', path.read_text()), re.M):
        heading = re.sub(r'\[([^\]]*)\]\([^)]*\)', r'\1', heading)
        slug = re.sub(r'[^\w\- ]', '', heading.lower()).replace(' ', '-')
        result.add(f'{slug}-{found[slug]}' if found[slug] else slug)
        found[slug] += 1
    return result


def broken_links(page):
    text = FENCE.sub('', page.read_text())
    targets = re.findall(r'\]\((?:<([^>]+)>|([^)\s]+))\)', text) + re.findall(r'(?:href|src)="([^"]+)()"', text)
    for a, b in targets:
        target = a or b
        if re.match(r'[a-z]+:', target):
            continue
        file, _, anchor = target.partition('#')
        path = (page.parent / urllib.parse.unquote(file)).resolve() if file else page
        if not path.exists():
            yield f'{target}: no such file'
        elif anchor and path.suffix == '.md' and urllib.parse.unquote(anchor) not in anchors(path):
            yield f'{target}: no such heading'


def main():
    failed = False
    pages = [(ROOT / 'docs/fi/README.md', None), *pairs()]
    for finnish, english in pages:
        fi = finnish.read_text()
        notes = [f'BROKEN LINK {x}' for x in broken_links(finnish)]
        if english and not english.exists():
            notes.append('BROKEN LINK the English page is gone')
        elif english:
            notes += [f'BROKEN LINK in the English page, {x}' for x in broken_links(english) if 'fi' in x]
            en = english.read_text()
            late = behind(finnish, english, fi, en)
            notes += [f'BEHIND: {late}'] if late else list(differences(fi, en))
        failed = failed or any(n.startswith('BROKEN') for n in notes)
        print(f'{finnish.relative_to(ROOT)}: {"ok" if not notes else ""}')
        for n in notes:
            print(f'    {n}')
    return failed


sys.exit(main())
