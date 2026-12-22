# LFMconnect

Distributed RoIP controller infrastructure: small radio nodes connect radios to
a control cluster, and people listen, talk and manage from a web browser or an
Android phone.

**Status:** early development. One control node, simulated radios and the web
dispatcher work together. The first real radio interface card, the Repeater
Builder RIM-Lite, has a driver that has not been tried with real hardware yet: see
[First test with a real radio](docs/first-radio-test.md). Try the rest with
[the test setup](docs/test-setup.md).

## Parts

| Part | Program | What it does |
| --- | --- | --- |
| Control node | `lfm-control` | Signs users in, routes talkgroup audio, decides who may transmit, serves the web dispatcher |
| Radio node | `lfm-node` | Sits next to one or more radios and handles their audio, PTT and squelch through radio interface cards |
| Android app | `android/` | A mobile dispatcher terminal: listen, talk and change channels |

## Build and test

You need Go 1.27 or newer, and golangci-lint 2.14 for `make lint`.

```sh
make build   # programs for this computer, in bin/
make test    # all tests
make check   # linters and tests, before a pull request
```

`make build-all` builds for x86-64 (such as the Dell Wyse 3040) and arm64
(Raspberry Pi). Each program is one file that needs no other libraries.

The Android app is built separately. See [android/README.md](android/README.md).

## Folders

| Folder | Contents |
| --- | --- |
| `cmd/` | One folder per program |
| `internal/` | Shared code |
| `phone/` | Shared core of the phone apps: connection, talk rules and audio |
| `android/` | The Android app |
| `deploy/control/` | Installing a control node (container) |
| `deploy/node/` | Installing a radio node (Debian) |
| `docs/` | Technical manual, user guides and design documents |

The [technical manual](docs/manual/technical-manual.md) explains how everything
works inside, with all settings, ports and limits.
Phone apps and other clients follow the [client interface](docs/client-interface.md).

See [CONTRIBUTING.md](CONTRIBUTING.md) before making changes, and
[SECURITY.md](SECURITY.md) for reporting a security problem privately.

## Licence

© 2026 Kauto Huopio OH2LFM.

LFMconnect is free software: you can redistribute it and/or modify it under the
terms of the GNU General Public License as published by the Free Software
Foundation, either version 2 of the License, or (at your option) any later
version.

LFMconnect is distributed in the hope that it will be useful, but WITHOUT ANY
WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A
PARTICULAR PURPOSE. See the [GNU General Public License](LICENSE) for more
details.

This covers everything in this repository, unless a file says otherwise. The
Gradle start scripts in `android/` are the work of others, under Apache-2.0.
[Dependencies and licences](docs/dependencies.md) lists what our programs
contain from others.
