# Contributing to LFMconnect

## Workflow

1. Create a branch from `main`.
2. Make the change, with tests.
3. Run `make check`.
4. Open a pull request. CI must pass before it is merged.

Keep each pull request to one subject, and explain why the change is needed.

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

- Go, formatted with `make fmt`. The linters are set up in `.golangci.yml`.
- Prefer the standard library. Programs must build with `CGO_ENABLED=0`, so
  that each stays a single file on both x86-64 and arm64.
- Radio hardware is reached only through the radio driver interface. Tests use
  the simulated radio card, so no hardware is needed.

## Dependencies and licences

The project will use the GPL, but the version is still open. Until it is chosen,
every dependency must work with both GPLv2 and GPLv3:

- **Fine:** MIT, BSD (2 or 3 clause), ISC, public domain, GPL-2.0-or-later.
- **Not now:** Apache-2.0 only (conflicts with GPLv2), GPL-2.0 only (conflicts
  with GPLv3), GPL-3.0 and AGPL-3.0 (conflict with GPLv2).

List each new direct dependency in [docs/dependencies.md](docs/dependencies.md),
and check the licences of what it brings along.

## Secrets and security

Never commit keys, passwords, tokens or real users' details. `.gitignore` blocks
the common file names, but it is only a safety net.

Nothing about a real installation belongs in this repository either: no real
domain names, node names, addresses or accounts, in code, tests, documents,
commit messages or pull requests. Make them settings that are filled in outside
the repository, and use `example.com` names in examples.

Report a security problem privately to the maintainer, not in an issue.
