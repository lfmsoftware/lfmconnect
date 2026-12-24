**English** | [Suomi](CONTRIBUTING.fi.md)

# Contributing to LFMconnect

## Workflow

Contributors can read this repository, and work in their own copy of it (a fork).
Only the maintainer, Kauto Huopio (`khuopio`), merges changes and makes releases.

1. For anything larger than a small fix, open an issue first, so that we agree on
   the idea before you spend time on it.
2. Choose **Fork** on GitHub, clone your fork, and create a branch from `main`.
3. Make the change, with tests.
4. Run `make check`.
5. Push the branch to your fork, and open a pull request to `main` of
   `lfmsoftware/lfmconnect`. The checks start when the maintainer has approved
   them, and must pass before the change is merged.

To bring your fork up to date, choose **Sync fork** on its page.

Keep each pull request to one subject, and explain why the change is needed.

While the repository is private, so is every fork of it. Please do not pass the
code or the releases on to others without asking. This is a request, and does not
limit your rights under the licence.

**The Go module path** is `github.com/lfmsoftware/lfmconnect`. The Android app keeps
the ID `io.github.khuopio.lfmconnect`, from before the project moved. Never change
the ID, because phones would then treat the app as a different one.

If the change affects anything that the
[technical manual](docs/manual/technical-manual.md) describes, correct the
manual's text in the same pull request, but leave its version number alone. New
versions and their PDFs are made separately. `go test ./docs/manual` finds
settings, web requests and fixed limits that no longer match.

## Rules that protect people on the air

These apply to every change, and tests must cover them:

- **No stuck transmitter.** A radio transmits only while fresh PTT heartbeats
  arrive, and the radio node enforces its own transmit time-out. Losing any
  program, link or computer must release PTT.
- **Network types stay separate.** Audio never passes between network types,
  such as RHA68 and HAM. Check this in configuration and again in the mixer.
- **Least privilege.** Check the user's rights on the server for every action.
  The web page hiding a button is not a check.

## Code

- The ESP32-S3 firmware is in C. Its `core/` follows the same rules as the Go radio
  node, and tests compare the two: change both together.
- Go, formatted with `make fmt`. The linters are set up in `.golangci.yml`.
- Prefer the standard library. Programs must build with `CGO_ENABLED=0`, so
  that each stays a single file on both x86-64 and arm64.
- Radio hardware is reached only through the radio driver interface. Tests use
  the simulated radio card, so no hardware is needed.

## Languages

The web page, the Android app and the control node's messages to people are in
English and Finnish. English is the original: write the text in English in the code,
and add the Finnish one in the same pull request:

| Text | Finnish version |
| --- | --- |
| Web page | `internal/control/web/fi.js` |
| Messages from the control node and `phone/` | `internal/lang/finnish.go` |
| Android app | `android/app/src/main/res/values-fi/strings.xml` |

Use the words in [the list of Finnish terms](docs/finnish-terms.md). Tests find
missing texts. If you do not know Finnish, say so in the pull request, and the
maintainer helps. Code, comments, settings, logs and scripts are in English only.

## Dependencies and licences

LFMconnect is under the [GNU GPL, version 2 or any later version](LICENSE)
(GPL-2.0-or-later). You keep the copyright to what you contribute, and by
contributing it you license it under the same terms. Contribute only what you
have the right to.

Each new source file, script and settings file starts with these lines, with the
year and the name of the copyright holder. Scripts have them after the `#!`
line. `go test ./internal/version` finds files without them:

```go
// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later
```

Every dependency, and all code copied from elsewhere, must work with both GPLv2
and GPLv3. Then our programs keep the choice of either version:

- **Fine:** MIT, BSD (2 or 3 clause), ISC, public domain, GPL-2.0-or-later,
  LGPL-2.1-or-later.
- **Ask first:** GPL-2.0 only, such as AllStarLink's app_rpt and Asterisk. It is
  allowed by our licence, but a program that contains it can only be passed on
  under GPLv2, and never together with GPLv3 code.
- **Not allowed:** Apache-2.0 only, GPL-3.0, LGPL-3.0 and AGPL-3.0. They conflict
  with GPLv2.

**One exception:** the ESP32-S3 firmware in `firmware/esp32-s3` may contain
Apache-2.0 and GPLv3 parts, because the chip maker's own software is Apache-2.0.
Kauto Huopio decided this on 24 December 2026. The finished firmware can then only be
passed on under GPLv3, so it must never contain anything that is GPL-2.0 only.
Our own source code there stays GPL-2.0-or-later, and nothing from those parts may
be copied into the rest of LFMconnect.

List each new direct dependency in [docs/dependencies.md](docs/dependencies.md),
and check the licences of what it brings along.

## Secrets and security

Never commit keys, passwords, tokens or real users' details. `.gitignore` blocks
the common file names, but it is only a safety net.

Nothing about a real installation belongs in this repository either: no real
domain names, node names, addresses or accounts, in code, tests, documents,
commit messages or pull requests. Make them settings that are filled in outside
the repository, and use `example.com` names in examples.

Report a security problem privately, as [SECURITY.md](SECURITY.md) tells. Never put
it in an issue or a pull request.
