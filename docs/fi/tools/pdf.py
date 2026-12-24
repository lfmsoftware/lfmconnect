#!/usr/bin/env python3
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

"""Makes the A4 PDFs of the Finnish documents that have a version number.

    python3 docs/fi/tools/pdf.py          only those that are missing
    python3 docs/fi/tools/pdf.py --all    all of them

The file names come from the table in docs/fi/README.md. It needs pandoc, and
Playwright for Node.js with Chromium.
"""

import json
import os
import pathlib
import re
import struct
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True  # no __pycache__ in the repository
from common import FI, ROOT, without_language_link

REPOSITORY = 'https://github.com/lfmsoftware/lfmconnect/blob/main/'

STYLE = '''
@page { size: A4; margin: 18mm 16mm 20mm; }
@page wide { size: A4 landscape; }
html { font: 10.5pt/1.55 Inter, "Liberation Sans", sans-serif; color: #1d1d1b; }
body { margin: 0; }
h1, h2, h3, h4 { font-family: "Liberation Serif", serif; font-weight: 500; line-height: 1.25; break-after: avoid; }
h1 { font-size: 22pt; margin: 0 0 6pt; }
h2 { font-size: 16pt; margin: 22pt 0 7pt; }
h3 { font-size: 13pt; margin: 16pt 0 5pt; }
h4 { font-size: 11.5pt; margin: 12pt 0 4pt; }
p { margin: 0 0 7pt; orphans: 2; widows: 2; }
ul, ol { margin: 0 0 8pt; padding-left: 18pt; }
li { margin-bottom: 3pt; }
li > p { margin-bottom: 3pt; }
a { color: #1b5fa8; text-decoration: none; }
code, pre { font-family: "Liberation Mono", monospace; font-size: 88%; background: #f4f4f3; border-radius: 3px; }
code { padding: 1px 3px; }
pre { padding: 8pt; white-space: pre-wrap; overflow-wrap: anywhere; line-height: 1.4; }
pre code { padding: 0; font-size: 100%; background: none; }
table { border-collapse: collapse; width: 100%; margin: 8pt 0 12pt; font-size: 9.5pt; line-height: 1.4; }
th { background: #f1f1f0; color: #555; font-weight: 500; }
th, td { text-align: left; vertical-align: top; padding: 5pt 7pt; border-bottom: 1px solid #d9d9d6; overflow-wrap: break-word; }
table.wide { page: wide; font-size: 8.5pt; }
tr { break-inside: avoid; }
blockquote { margin: 0 0 8pt; padding-left: 10pt; border-left: 3px solid #d9d9d6; }
img { max-width: 100%; max-height: 225mm; border-radius: 5px; }
p.heading { break-after: avoid; }
p:has(> img) { break-inside: avoid; break-after: avoid; }
'''

PRINT = '''
const { chromium } = require('playwright');
(async () => {
  const browser = await chromium.launch();
  await Promise.all(JSON.parse(require('fs').readFileSync(process.argv[2])).map(async (d) => {
    const page = await browser.newPage();
    await page.goto('file://' + d.html);
    await page.pdf({
      path: d.pdf, preferCSSPageSize: true, printBackground: true, tagged: true, outline: true, displayHeaderFooter: true,
      headerTemplate: '<span></span>',
      footerTemplate: `<div style="font: 7px DejaVu Sans, sans-serif; color: #777; width: 100%; margin: 0 16mm; display: flex; justify-content: space-between">
        <span>${d.footer}</span><span><span class="pageNumber"></span> / <span class="totalPages"></span></span></div>`,
    });
    console.log(d.pdf);
  }));
  await browser.close();
})().catch((e) => { console.error(e); process.exit(1); });
'''


def width(path):
    """Returns the width on paper in millimetres, if the picture gives it."""
    data = path.read_bytes()
    i = data.find(b'pHYs', 0, 200)
    if i < 0:
        return None
    return struct.unpack('>I', data[16:20])[0] / struct.unpack('>I', data[i + 4:i + 8])[0] * 1000


def page(document):
    text = without_language_link(document.read_text())
    html = subprocess.run(['pandoc', '-f', 'gfm', '-t', 'html', '--wrap=none'], input=text,
                          capture_output=True, text=True, check=True).stdout

    def picture(m):
        path = document.parent / m[1]
        mm = width(path)
        return f'<img src="{path.as_uri()}"' + (f' style="width: {mm:.1f}mm"' if mm else '')

    def link(m):
        if re.match(r'#|[a-z]+:', m[1]):
            return m[0]
        path = os.path.relpath(os.path.normpath(document.parent / m[1]), ROOT)
        return f'href="{REPOSITORY}{path}"'

    html = re.sub(r'<img src="([^"]+)"', picture, html)
    html = re.sub(r'href="([^"]+)"', link, html)
    # A line in bold only is a heading in all but name.
    html = re.sub(r'<p>(?=<strong>[^<]*</strong></p>)', '<p class="heading">', html)
    # Names and paths may break after a mark, not in the middle of a word.
    html = re.sub(r'<code>(.*?)</code>', lambda m: re.sub(r'(?<=\w)([/_|-])(?=[^\W\d])', r'\1<wbr>', m[0]), html)
    # Without the widths that pandoc takes from the dashes of the Markdown.
    html = re.sub(r'<colgroup>.*?</colgroup>', '', html, flags=re.S)
    # A table with many columns gets a page of its own on its side. Otherwise its
    # long Finnish words would make the browser shrink the whole document.
    html = re.sub(r'<table>(\s*<thead>.*?</thead>)',
                  lambda m: f'<table class="wide">{m[1]}' if m[1].count('</th>') > 6 else m[0], html, flags=re.S)
    title = re.search(r'^# (.+)', text, re.M)[1]
    head = f'<!doctype html><html lang="fi"><meta charset="utf-8"><title>{title}</title><style>{STYLE}</style>'
    return title, head + html


def main():
    jobs = []
    table = re.findall(r'^\| \[[^]]+\]\(([^)]+)\) \|[^|]*\| \[PDF\]\(<([^>]+)>', (FI / 'README.md').read_text(), re.M)
    with tempfile.TemporaryDirectory() as folder:
        for i, (md, pdf) in enumerate(table):
            document, target = FI / md, FI / pdf
            v = re.search(r'^Versio (\S+)', document.read_text(), re.M)[1]
            if not pdf.endswith(f' v{v}.pdf'):
                sys.exit(f'{md} is version {v}, but docs/fi/README.md names {pdf}')
            if target.exists() and '--all' not in sys.argv:
                continue
            target.parent.mkdir(exist_ok=True)
            title, html = page(document)
            if not title.startswith('LFMconnect'):
                title = f'LFMconnect: {title[0].lower()}{title[1:]}'
            file = pathlib.Path(folder, f'{i}.html')
            file.write_text(html)
            jobs.append({'html': str(file), 'pdf': str(target),
                         'footer': f'{title} · Versio {v} · © 2026 Kauto Huopio OH2LFM · GPL-2.0-or-later'})
        script, data = pathlib.Path(folder, 'print.js'), pathlib.Path(folder, 'jobs.json')
        script.write_text(PRINT)
        data.write_text(json.dumps(jobs))
        modules = subprocess.run(['npm', 'root', '-g'], capture_output=True, text=True, check=True).stdout.strip()
        subprocess.run(['node', script, data], check=True, env={**os.environ, 'NODE_PATH': modules})


main()
