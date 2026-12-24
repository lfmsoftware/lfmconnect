**English** | [Suomi](../fi/design/esp32-s3-feasibility-study.md)

# LFMconnect: ESP32-S3 radio node feasibility study

Version 0.1 · Dec 24, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Summary

An ESP32-S3 radio node is feasible, and it can work with today’s control node without any change to it. A throwaway test program, run in an emulated ESP32-S3, enrolled with a real enrolment code, carried speech both ways, changed channel, obeyed the PTT safety rules and downloaded an update. The control node was the current, unchanged software.

Three things are not proven yet: real hardware, the audio connection to a radio, and long-term reliability. They need a test board on the bench.

**Recommendation:** go on in stages, starting with an inexpensive ready-made board. Do not design an LFMconnect board before that bench test passes. The Raspberry Pi and small PC nodes stay the main ones.

**One decision is needed first.** The easiest software parts for this chip do not fit the project’s present licence rule. The recommended answer is an exception for this firmware only (see Licences).

## What was tested

The test ran in Espressif’s own emulator, against the control node software of 24 Dec 2026. The test program is about 490 lines of C on top of ESP-IDF 6.1.1, wolfSSL 5.9.6 and libopus 1.6.1.

| Test | Result |
|---|---|
| Enrolment with a real single-use code, checking the cluster’s certificate | Works |
| TLS 1.3 link with the node’s own Ed25519 certificate | Works |
| Speech to the radio over UDP, 3 s | All 150 or so frames decoded, none lost, correct level |
| Speech from the radio, 2 s, sent at 16 kHz | All 100 packets decoded by the present Go decoder, correct level |
| Speech when UDP is blocked | Moves to the TCP link, works |
| Channel change from the control node | Works |
| The node’s own transmit time-out, set to 6 s | Cut PTT after 6.0 s |
| Network cable pulled during a transmission | PTT released in about 0.7 s (the limit is 0.8 s) |
| Control node stopped during a transmission | PTT released at once |
| Return after a network break | Works by itself, but took 27 s in one run |
| Update offered and downloaded during speech | 1.5 MB received intact, speech not disturbed |

The emulator does not show real speed, real electrical behaviour or real network faults. The speech was a test tone, so nobody has judged how it sounds.

Two weak points of the test program must be done better in real firmware. Reconnecting was slow, because one connection attempt waited for another. The management link also dropped once after the download, because the program sent no status while downloading.

## Compatibility with the network

The control node cannot tell the difference as long as the firmware follows the same rules as the Go radio node.

| Function | On an ESP32-S3 | Control node change |
|---|---|---|
| Enrolment, encryption, node identity | Same; tested | None |
| Speech and heartbeats over UDP, behind NAT | Same packets, always started by the node; no real NAT router tried | None |
| PTT safety: fresh heartbeats, time-out timer, card check | Same three rules, plus a separate hardware guard | None |
| Speech coding | Opus, coded at 16 kHz instead of 48 kHz; every Opus receiver handles both | None |
| Status, levels and fault report | Same messages; levels and report not tested in detail | None |
| Channel change | Same; tested up to the control node’s order | None |
| Choosing the interface on the Management page | Works today under the name “Other CM108/CM119 card” | One new list entry, so that the right name shows |
| Updates through the control node | Same method; download tested, installing not | None in the program. Each release must also build, sign and include the ESP32 file |

Some things are different by nature:

- **One radio per board.** The Go node can run several radios. The network has no problem with a node that has only one.
- **Its own firmware.** A Go node update cannot be used on it, and the reverse.
- **Fixed interface.** The audio and control lines are on the board instead of on a USB card.

## Is the chip powerful enough?

Yes, for one radio. The figures below are estimates for a 240 MHz ESP32-S3, which has two processor cores.

| Work | Share of one core |
|---|---|
| Coding speech at 16 kHz, medium quality | about 49% ([published measurement](https://components.espressif.com/components/esphome/micro-opus/versions/0.3.5/examples/encode_benchmark?language=)) |
| Coding speech at 48 kHz, medium quality | about 64% (estimate) |
| Decoding speech at 16 kHz | about 4% (estimate) |
| Encrypting speech packets | under 1% (estimate) |

The estimates come from counting instructions in the emulator and scaling them with the published measurement. The bench test must replace them with real measurements. Coding at 16 kHz is recommended. It covers sound up to 8 kHz, well above what an FM voice channel carries.

Making a secure connection costs about one to two seconds of one core with the compact encryption code used in the test. That happens only when connecting, and speech can run on the other core.

**Memory** is sufficient without extra memory chips. With both links open and speech running, about 140 KB of 300 KB was free, and 88 KB at worst during an update. The program is 0.7 MB. An 8 MB flash chip has ample room for two versions, so that a failed update can be undone.

This matters for cold and hot sites. The module without extra memory is rated for −40 to 105 °C, and the one with 8 MB of fast extra memory for only −40 to 65 °C ([module data sheet](https://documentation.espressif.com/esp32-s3-wroom-1_wroom-1u_datasheet_en.html)). The Ethernet chip W5500 is rated for −40 to 85 °C ([distributor data](https://www.digikey.ca/en/products/detail/wiznet/W5500/4425702)).

## Hardware

Start with a ready-made board, and design an LFMconnect board only after the bench test.

**Bench test:** the [Waveshare ESP32-S3-ETH](https://www.waveshare.com/esp32-s3-eth.htm) has the chip, wired Ethernet and optional power over the network cable, for about 17 to 28 USD. An audio codec module and a small PTT and squelch circuit are added to it.

**Own board, later:**

![Proposed board: the ESP32-S3 with the network chip, audio codec, PTT guard and isolated lines between the control node and the radio](images/esp32-s3-board.png)

- **PTT guard:** a small circuit keeps PTT on only while the chip sends steady pulses. If the program stops or the chip restarts, the radio stops transmitting. It takes over the job that the system’s watchdog and the USB card’s own cut-off have today.
- **Isolation:** PTT, squelch, channel lines and audio are isolated from the radio, against ground loops and lightning.
- **Wired network only.** Wi-Fi is left out: it is less reliable, and its software comes only in compiled form.
- **Power:** roughly 1 W, estimated from data sheets. The chip takes up to about 80 mA and the Ethernet chip 132 mA, at 3.3 V, before losses and the audio part.

**A possible shortcut:** the ESP32-S3 can also work as a USB host, and Espressif has a [driver for USB sound cards](https://components.espressif.com/components/espressif/usb_host_uac/versions/1.5.0/readme). It might therefore run the present RIM-Lite card. Sound and PTT control together on one card are not confirmed, so this is a side test, not the plan.

**A newer chip to watch:** the ESP32-S31 has been in production since July 2026 and has [Ethernet built in](https://blog.quadmeup.com/2026/11/09/esp32-s31-specs-architecture-and-esp32-s3-c3-comparison/). The S3 is the safer start, because it has been in use for years. The firmware should be written so that it can move to the S31 later.

## Security

The network side can be as strong as on the present node. Someone who has the board in hand is the harder case.

- **The TLS library decides much.** The cluster uses Ed25519 certificates. Mbed TLS, the library that comes with ESP-IDF, [does not support them](https://github.com/Mbed-TLS/mbedtls/issues/3757). wolfSSL does, and the test used it.
- **Signed updates:** the board accepts only firmware signed with the project’s key. This works from the first version.
- **Locking the chip:** Secure Boot and flash encryption protect the node’s key from someone who steals the board. Locking [cannot be undone](https://docs.espressif.com/projects/esp-idf/en/v6.1.1/esp32s3/security/secure-boot-v2.html), and losing the signing keys would end updates for good. Keep test boards unlocked and decide this before the field trial.
- **A stolen node** can be shut out from the control node, as today.
- **Clock:** the board has no battery clock, but certificates need the right time. The firmware must get the time safely at start. The test program took it from outside, so this is still to be solved.

## Licences

The project accepts only parts that fit both GPLv2 and GPLv3. ESP-IDF is under Apache-2.0, which fits [GPLv3 but not GPLv2](https://www.gnu.org/l/license-list.html). wolfSSL [moved to GPLv3 in 2025](https://www.wolfssl.com/?p=46088).

| Choice | What it means |
|---|---|
| **A. Exception for this firmware (recommended)** | Our own source code stays GPL-2.0-or-later. The finished ESP32 firmware is passed on under GPLv3. Nothing changes for the control node, the Go radio node or the apps. |
| B. Keep the rule, write in Rust | The main parts can be had under the MIT licence, for example [esp-hal](https://github.com/esp-rs/esp-hal). None of this has been tested here, and some of the parts are younger. |
| C. Change the control node to accept other certificates | Avoids wolfSSL but not ESP-IDF, so the exception is still needed. It also breaks the aim of an unchanged control node. |

Choice A has two consequences. The ESP32 firmware could not include GPLv2-only code, such as AllStarLink’s. GPLv3 can also require that people who receive a board are able to install their own changed firmware, which must be settled before boards are handed out locked. This is a reading of the licences, not legal advice.

One small ready-compiled Cadence library in ESP-IDF, libxt_hal, ends up in the firmware. Its licence and source must be checked before anything is published.

## Main risks

| Risk | Effect | What to do |
|---|---|---|
| Two versions of the node software drift apart | A change works on one node type only | One shared set of tests that both must pass before every release. The emulator test shows that this can run without hardware |
| Unsafe PTT because of a program fault | Transmitter stays on | Hardware PTT guard, and tests that stop the program on purpose |
| Noise or hum in the audio | Poor speech | Bench test with a real radio before any board design |
| C code is easier to get wrong than Go | Crashes or security holes | Small program, strict checks, tests with damaged messages, outside review |
| Work taken from the main node | The first real radio test is delayed | The Go node and its first radio test go first |

## Work plan

Each stage ends with a clear yes or no before the next one starts.

1. **Bench prototype.** Ready-made board, audio codec and a dummy load. Pass: real processor load under 70% of one core, clean speech both ways, PTT off after every kind of failure, and a week without a fault.
2. **Full firmware.** Everything that the Go node does for one radio: about 3,500 lines of Go, without tests, to be matched. Pass: the shared tests, and an update that is undone by itself when it fails.
3. **Own board.** Open design with the PTT guard, isolation and a 10 to 15 V supply. Pass: temperature, interference and power-cut tests.
4. **Field trial.** One indoor site first, then one unheated site.

For a board that is given or sold to others, EU radio and cybersecurity rules may apply. Espressif says that the [maker of the end product stays responsible](https://developer.espressif.com/blog/2025/04/esp32-red-da-en18031-compliance-guide/), also when the module is certified. This must be checked before stage 3.

## Decisions needed

- Is GPLv3 acceptable for the finished ESP32 firmware (choice A)?
- May stage 1 start, with one or two Waveshare boards and audio modules?

## Not covered

Similar open projects exist, such as [svxlink-esp32](https://github.com/UR5KBE/svxlink-esp32) and [SVX-Talkie](https://github.com/s1lviu/SVX-Talkie). Their pages could not be opened during this study. They should be read in stage 1, because they may already have solved audio and PTT problems.
