<h1 align="center">
  <img src="docs/images/banner.png" alt="LFMconnect: Tactical radio networks, from anywhere. Listen, talk and manage radios over the network, from a web browser or an Android phone." width="100%">
</h1>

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
> - **Passkeys are missing.** Everyone signs in with a password, and managers
>   also with a one-time code.
> - **You cannot reset a forgotten password yourself.** A cluster manager has to
>   send a new invitation. There can be only one cluster manager, and nothing
>   accepts the recovery key yet, so a manager who loses access cannot get back in.
> - **There is only one control node.** If it stops, everything stops.
> - **Nobody outside the project has reviewed its security.**
>
> The technical manual lists [what is missing](docs/manual/technical-manual.md#limits-and-plans).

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
