<h1 align="center">
  <img src="docs/images/banner.png" alt="LFMconnect: Tactical radio networks, from anywhere. Listen, talk and manage radios over the network, from a web browser or an Android phone." width="100%">
</h1>

<p align="center">
  <b>English</b> · <a href="README.fi.md">Suomi</a>
</p>

<p align="center">
  <a href="docs/test-setup.md"><b>Try it without a radio</b></a> ·
  <a href="docs/guides/README.md">User guides</a> ·
  <a href="docs/manual/technical-manual.md">Technical manual</a> ·
  <a href="docs/design/README.md">Design documents</a> ·
  <a href="https://github.com/lfmsoftware/lfmconnect/releases">Downloads</a>
</p>

Distributed RoIP (radio over IP) controller infrastructure: small radio nodes
connect radios to a control cluster, and people listen, talk and manage from a
web browser or an Android phone.

> [!WARNING]
> **This is an early test version. Do not rely on it for real radio traffic,
> least of all in an emergency.**
>
> - **No real radio has been tried yet.** The software has been tested only with
>   simulated radios. The driver for the first real interface card, the Repeater
>   Builder RIM-Lite, has never been used with a real card. The
>   [first test with a real radio](docs/first-radio-test.md) must be done on a
>   dummy load.
> - **The ready-made radio node images have not been tried on real computers**, only
>   in virtual machines, and Wi-Fi only with a simulated chip.
> - **Passkeys are missing.** Everyone signs in with a password, and managers
>   also with a one-time code. Other users can use one too, and a manager can
>   require it.
> - **You cannot reset a forgotten password yourself.** A cluster manager has to
>   send a new invitation. There can be only one cluster manager, and nothing
>   accepts the recovery key yet, so a manager who loses access cannot get back in.
> - **There is only one control node.** If it stops, everything stops.
> - **Nobody outside the project has reviewed its security.**
>
> The technical manual lists [what is missing](docs/manual/technical-manual.md#limits-and-plans).

## Latest developments

As of 24 December 2026, the newest release is
[0.12.0](https://github.com/lfmsoftware/lfmconnect/releases/tag/v0.12.0).

- **Raspberry Pi Zero 2 W and Wi-Fi.** The same memory card image now fits the
  Raspberry Pi 4, 5 and Zero 2 W, and each of them can use
  [Wi-Fi](deploy/node/README.md#wi-fi) instead of a cable.
- **A radio node on a microcontroller.** Bench firmware for the
  [ESP32-S3](firmware/esp32-s3/README.md), with a parts list and wiring. It works
  with the control node as it is. It has run only in an emulator, so what comes next
  is the first test on a real board.
- **Authenticator apps for everyone.** Any user can protect their sign-in with one,
  and a cluster manager can require it.
- **Radio nodes behind NAT.** Their speech now travels over UDP, always started by
  the node, so the site needs no open ports.
- **Updating a control node with one command:**
  [`sudo lfm-update 0.12.0`](deploy/control/README.md#updating).

## What it looks like

Each talkgroup has its own panel, with its radios and the dispatchers who are
listening. Here the dispatcher is talking in one talkgroup while a call comes in
on another.

![The web dispatcher with three talkgroup panels: talking in Rescue 1, receiving from the Harbour radio in Rescue 2, and an idle test net](docs/images/dispatcher.png)

The Android app is a dispatcher terminal for the pocket: receiving on the left,
talking on the right.

<p align="center">
  <img src="docs/guides/images/android-app.png" alt="The Android app while receiving and while talking" width="640">
</p>

The radios in these pictures are simulated.

## How it works

![People use the web dispatcher or the Android app. Both connect to the control node, which connects to radio nodes at the radio sites. Each radio node has one or more radios. More control nodes are planned.](docs/images/concept.png)

| Part | Program | What it does |
| --- | --- | --- |
| Control node | `lfm-control` | Signs users in, routes talkgroup audio, decides who may transmit, serves the web dispatcher |
| Radio node | `lfm-node` | Sits next to one or more radios and handles their audio, PTT and squelch through radio interface cards |
| Radio node on an ESP32-S3 | `firmware/esp32-s3/` | The same for one radio, on a microcontroller. A prototype for the bench only |
| Android app | `android/` | A mobile dispatcher terminal: listen, talk and change channels |

Some of what works in this version:

- **Talkgroups.** One person talks at a time. A dispatcher can talk to several
  talkgroups at once, and the talkgroups still never hear each other.
- **Rights for each user.** Listen only, talk, or also change channels, for all
  talkgroups or just one.
- **Guards against a stuck transmitter.** Talk time limits, and a radio node that
  releases PTT when it loses the control node.
- **Radio nodes that look after themselves.** They work behind NAT, and nodes
  installed from our images update themselves.

## Try it

You can try it without a radio: follow [the test setup](docs/test-setup.md).
You are responsible for having the licences that your radios need.

## Future developments

None of this works yet. The [concept plan](docs/design/concept-plan.md) has the
details, and parts of it are still proposals.

**Several control nodes.** Today everything stops if the only control node stops.
The plan is a cluster of equal control nodes that keep each other up to date.
Each radio node connects to at least two of them, and if one fails, another takes
over within seconds. If the network splits, each part keeps working with the
radios and users it can reach.

![The planned cluster: control nodes A, B and C keep in step. People connect to any of them. Each radio node has one connection in use and a second one to another control node, ready to take over.](docs/images/future-cluster.png)

Other plans:

- **Safer sign-in** with passkeys, which must come before a second control node
  can join.
- **Recording and replay** for chosen talkgroups, with strict rights.
- **Emergency cross-connect** between talkgroups, for a limited time and only by
  specially authorised people.
- **An iPhone and iPad app.**
- **An open LFMconnect board** with an ESP32-S3, a low-cost radio node for one radio.
  It will be designed only after the bench prototype has worked with a real radio.
- **More kinds of radios:** full-duplex repeaters, DMR and others.
- **SIP**, to connect telephone systems.

## Build and test

You need Go 1.27 or newer, and golangci-lint 2.14 for `make lint`.

```sh
make build   # programs for this computer, in bin/
make test    # all tests
make check   # linters and tests, before a pull request
```

`make build-all` builds for x86-64 (such as the Dell Wyse 3040) and arm64
(Raspberry Pi). Each program is one file that needs no other libraries.

The Android app and the ESP32-S3 firmware are built separately. See
[android/README.md](android/README.md) and
[firmware/esp32-s3/README.md](firmware/esp32-s3/README.md#build).

## Folders

| Folder | Contents |
| --- | --- |
| `cmd/` | One folder per program |
| `internal/` | Shared code |
| `phone/` | Shared core of the phone apps: connection, talk rules and audio |
| `android/` | The Android app |
| `deploy/control/` | Installing a control node (container) |
| `deploy/node/` | Installing a radio node (Debian) |
| `firmware/esp32-s3/` | The bench prototype of a radio node on an ESP32-S3 |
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
The source code of the ESP32-S3 firmware is under the same licence as the rest, but
the finished firmware contains parts of others and can only be passed on under GPLv3.
[Dependencies and licences](docs/dependencies.md) lists what our programs
contain from others.
