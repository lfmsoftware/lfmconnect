# LFMconnect

Distributed RoIP controller infrastructure: small radio nodes connect radios to
a control cluster, and people listen, talk and manage from a web browser.

**Status:** early development. One control node, simulated radios and the web
dispatcher work together. Real radio interface cards are not supported yet. Try
it with [the test setup](docs/test-setup.md).

## Parts

| Part | Program | What it does |
| --- | --- | --- |
| Control node | `lfm-control` | Signs users in, routes talkgroup audio, decides who may transmit, serves the web dispatcher |
| Radio node | `lfm-node` | Sits next to a radio and handles its audio, PTT, squelch and channel through a radio interface card |

## Build and test

You need Go 1.27 or newer, and golangci-lint 2.14 for `make lint`.

```sh
make build   # programs for this computer, in bin/
make test    # all tests
make check   # linters and tests, before a pull request
```

`make build-all` builds for x86-64 (such as the Dell Wyse 3040) and arm64
(Raspberry Pi). Each program is one file that needs no other libraries.

## Folders

| Folder | Contents |
| --- | --- |
| `cmd/` | One folder per program |
| `internal/` | Shared code |
| `deploy/control/` | Installing a control node (container) |
| `deploy/node/` | Installing a radio node (Debian) |
| `docs/` | Developer documentation |

Phone apps and other clients follow the [client interface](docs/client-interface.md).

See [CONTRIBUTING.md](CONTRIBUTING.md) before making changes.

## Licence

LFMconnect will be released under the GNU GPL. The version is not chosen yet, so
there is no licence file. It will be added before the first public release.

Copyright Kauto Huopio OH2LFM.
