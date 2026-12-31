**English** | [Suomi](../fi/design/radio-interface-considerations.md)

# LFMconnect: radio interface considerations

Version 0.10 · Dec 22, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Summary

Every LFMconnect radio node connects to its radio through a **dedicated radio interface card**. The node computer’s own GPIO pins are never wired to the radio: all audio, PTT, squelch and channel-select lines go through the card, which provides the isolation.

Two forms of card are considered. A **USB interface** built on the C-Media CM108 or CM119 chip works with any node computer; the Masters Communications RA-series and the DMK Engineering URI are the first to test. A **Raspberry Pi HAT** plugs straight onto a Pi; the ICS PI-REPEATER boards are the closest existing product, and an own open LFMconnect HAT design is a realistic option. Both forms use the same driver interface in the node software.

**Design principle: versatile and accommodating.** LFMconnect does not lock in one card or one node computer. Any interface card that provides the required signals can be supported by adding a card profile, and both USB cards and HATs, on Raspberry Pi as well as x86 node computers, are first-class options.

The Motorola CM360 connects through its rear accessory connector: receive and transmit audio, PTT, a squelch-detect output, and up to 4 channels through two channel-select inputs. No radio programming is done over the interface.

## What the interface must provide

| Need | Detail | Why |
|---|---|---|
| Receive audio | Line-level audio from the radio into the node | Heard by dispatchers and talkgroup members |
| Transmit audio | Line-level audio from the node to the radio’s microphone or data input | Dispatcher and talkgroup speech to the radio |
| PTT output | Keys the transmitter, through an opto-isolator or open-collector switch | Transmit control with a hard time-out on the node |
| Squelch / COS input | Signal from the radio when a carrier (or valid CTCSS) is received | Sends audio only when someone talks; shows activity in the UI |
| Channel-select outputs | A few digital lines for radios that change channel through pins (CM360: up to 4 channels on 2 lines) | Remote channel change |
| Electrical isolation | Isolated audio and control lines | Avoids ground loops and protects the node from radio-side faults |
| Full-duplex audio | Receive and transmit paths open at the same time | Needed for repeaters later; harmless for simplex radios |
| Linux support without custom drivers | Standard USB audio class plus HID GPIO, or a mainline I2S codec driver for a HAT | Simple, robust node image and over-the-air updates |

## Off-the-shelf USB radio interfaces compared

USB radio interfaces are a mature product category, mostly built for amateur radio linking (AllStarLink, EchoLink). Most use a CM108 or CM119 USB sound chip. The chip’s own GPIO pins carry PTT and COS, and Linux sees it as a standard sound card with no driver needed. One driver in the node software can therefore cover the whole class.

| Interface | Signals | Fit for LFMconnect |
|---|---|---|
| [Masters Communications RA-series](https://allstarlink.github.io/adv-topics/radio-connections) (e.g. RA-35, RA-40) | CM119A audio, PTT, COS, CTCSS input | Strong candidate for radios and later repeaters; commercial, proven in repeater linking |
| [DMK Engineering URI](https://allstarlink.github.io/adv-topics/radio-connections) | CM108-class audio, PTT, COS, spare GPIO | Long-standing AllStarLink reference interface |
| [SHARI](https://allstarlink.github.io/adv-topics/radio-connections) (Kits4Hams), USB or Pi HAT | Interface with a built-in low-power radio | Good for a lab or test node, not for connecting an external radio |
| [AIOC, All-In-One-Cable](https://github.com/skuep/aioc) | Open-source hardware (MIT): sound card, PTT through serial or CM108-style HID, external COS input from hardware v1.2 | Cheap and open; aimed at handhelds with TRS plugs, so mobile radios and repeaters need an adapter board |
| [Digirig Mobile](https://digirig.net/product/digirig-mobile/) | CM108 audio, PTT from serial RTS, separate serial port for radio control | Good for radios controlled over serial (CAT); COS is not a documented input |
| DIY CM108/CM119 USB sound fob | GPIO soldered for PTT, COS and CTCSS | Cheapest, but hand-built and not repeatable at scale |

The open-source AllStarLink project already drives these interfaces and is worth studying for driver behaviour. Its app\_rpt code is GPL-2.0 only, and LFMconnect is GPL-2.0-or-later, so it could be reused. A program that contains it can only be passed on under GPLv2, though, so the project rule is to ask first; it mainly serves as a reference.

## Raspberry Pi HAT option

A HAT is a board that plugs onto the Raspberry Pi’s 40-pin header. As a radio interface it replaces the USB sound card and cable with one compact, screwed-down unit.

**Existing HATs**

| Product | What it offers | Fit for LFMconnect |
|---|---|---|
| [ICS PI-REPEATER-2X](https://manuals.online/ics/computer-hardware/pi-repeater-2x/user-manual/17g84) (also a 1-port 1X) | Two radio ports; per port COS input (3–18 V, selectable polarity), CTCSS input and encode, open-collector PTT, adjustable audio levels; SGTL5000 codec on the Pi’s I2S bus; extra GPIO, ADC and I2C headers | Closest match; built for SvxLink repeater controllers. Isolation is not documented, and channel-select lines would come from its GPIO expansion |
| [NW Digital Radio DRAWS](https://nwdigitalradio.com/products/draws™) | Two radio ports on Mini DIN-6, GPS with PPS, accessory port, 9–15 V input | Shown as sold out; aimed at digital modes |
| [DL1COM SvxLink interface HAT](https://github.com/dl1com/c14_rpi_svxlink_if) | Open hardware (CC-BY-SA-4.0, KiCad): isolated audio, PTT and squelch, level trimmers, DB9 radio connector, ADC for telemetry | Good starting point for an own design, but has no sound chip (needs a USB sound card) and no published test status |
| [SHARI Pi HAT](https://allstarlink.github.io/adv-topics/radio-connections) (Kits4Hams) | Interface with a built-in low-power radio | Not for connecting an external radio |
| [Raspberry Pi Codec Zero](https://www.raspberrypi.com/products/codec-zero/) | Official audio HAT with DA7212 codec, in production until at least January 2028 | Audio only, no radio signals; possible building block, not a radio interface |

**A new LFMconnect radio HAT (concept)**

- I2S audio codec with mainline Linux support (SGTL5000 or DA7212 class), full duplex.

- Transformer-isolated receive and transmit audio with level trimmers.

- Opto-isolated PTT output and at least 3 opto-isolated channel-select outputs.

- Opto-isolated COS and CTCSS-detect inputs with selectable polarity.

- 12 V input with a DC-DC converter that also powers the Pi, plus supercap hold-up for a clean shutdown.

- HAT ID EEPROM, so the node software recognises the board automatically.

- One radio connector (for example DB15 or RJ45) with a short adapter cable per radio family, starting with the CM360.

- Published as open hardware in KiCad under CERN-OHL-S.

**USB interface or HAT**

| Aspect | USB interface card | Raspberry Pi HAT |
|---|---|---|
| Node computers | Any: Raspberry Pi, x86 thin clients, mini PCs | Raspberry Pi (and pin-compatible boards) only |
| Availability | Several products shipping today | Few products; ICS boards closest; own design takes months |
| Drivers | Standard USB audio and HID, no setup | Device-tree overlay per codec; well supported for common codecs |
| Robustness | Cable and plug can work loose; USB resets possible | One screwed-down unit, no cable between card and computer |
| Power | From USB; radio and node powered separately | Can feed the Pi from the radio’s 12 V supply |
| Cost per node | Moderate, fixed by vendor | Low in volume for an own design, but needs development and EMC testing |

**Recommendation:** support both forms from the start, behind one radio driver interface in the node software. Each supported card gets a small profile: audio device, which lines are PTT, COS, CTCSS and channel select, and their polarity. Begin the prototype with a USB interface card, because it runs on any node computer, and test an ICS PI-REPEATER board on a Pi in parallel. An open LFMconnect HAT can follow in the pilot phase, reusing ideas from the DL1COM design.

## Radio driver model (proposal)

The choice of interface card stays open (decided), and the software is built to support several kinds of interface side by side. The radio node software, written in Go, talks to every card through **one driver interface**. One radio node can run several radios, each with its own card. The software has three layers: a common safety layer shared by every card (dead-man rule, time-out timer, unkey on fault), a driver per family of cards, and a profile per card model. Cards are chosen and adjusted on the Management page. The rest of the system never needs to know which card is in use.

**What every driver provides**

| Function | Behaviour |
|---|---|
| Receive audio | Continuous stream of fixed-size frames (for example 20 ms, 48 kHz mono) from the radio, with the driver’s reported latency |
| Transmit audio | Frames to the radio, in the same format, open at the same time as receive audio where the card supports full duplex |
| PTT | Key or unkey on command, with the actual line state reported back. The node core enforces the dead-man rule and time-out timer; the driver also unkeys if the node software stops |
| Squelch / COS | Event on every change, with a timestamp. CTCSS detect is reported separately where the card has it |
| Channel select | Set channel *n*. The profile maps channels to lines (binary-coded or one line per channel); readback is reported if the radio supports it |
| Capabilities | On start, the driver reports what the card can do: number of radio ports, full duplex, COS, CTCSS detect, number of channel lines, channel readback, adjustable audio levels |
| Health | Events when the device disappears, recovers or resets, so the node can alarm and reconnect |

A card with two radio ports (such as the ICS PI-REPEATER-2X) appears as two separate radios.

**Status (22 Dec 2026):** the first real driver, for the Repeater Builder RIM-Lite (a CM108-class USB card), is in development under the USB CM108/CM119 driver. It has been tested only against a simulated USB card, not yet with real hardware. The first radio test is planned on a Raspberry Pi 4 or 5.

**Planned drivers**

| Driver | Covers |
|---|---|
| USB CM108/CM119 | Standard USB audio plus HID GPIO: Masters RA-series, DMK URI, AIOC in HID mode, DIY sound fobs |
| USB audio with serial PTT | PTT on serial RTS or DTR: Digirig Mobile, AIOC in serial mode |
| I2S HAT | Pi HATs with an I2S codec and GPIO lines described by the profile: ICS PI-REPEATER boards, a future LFMconnect HAT |
| **Simulated** | A software card for development and testing: test audio or loopback, simulated squelch, logged PTT and channel lines, and injected faults such as stuck squelch or a lost device. Development and automated tests start with it, before any hardware is chosen |

**Profiles**

A profile is part of the node software (one per card model), not a separate text file. It says how to recognise the card (USB vendor and product ID, or the HAT’s ID EEPROM), which lines carry PTT, COS, CTCSS and channel select, their polarity, default audio levels and the channel coding. For the CM360 the coding is 2 binary lines, giving 4 channels. Supporting a new card that fits an existing driver needs only a new profile, not a new driver.

## Connecting the Motorola CM360

The CM360’s rear accessory connector has programmable pins. Their functions are set once in the radio’s own programming, after which LFMconnect only reads and drives the lines.

- **Squelch detect:** one pin is set as a squelch-detect output, wired to the interface’s COS input, so the node knows exactly when the radio is receiving.

- **Channel select:** other pins are set as channel-select inputs. The node drives them through opto-isolated outputs, reaching up to 4 channels. Motorola’s CM service manual lists only pins 8, 12 and 14 as programmable inputs and outputs, and one of them carries the squelch, so two lines remain. Kauto accepted 4 channels on 31 Dec 2026.

- **Audio and PTT:** receive audio, transmit audio and PTT also come from the accessory connector, so one cable carries everything.

- **Channel lines source:** the lines come from isolated outputs on the radio interface card itself, never from the node computer’s own GPIO. Two binary-coded lines reach the 4 channels.

- **Channel readback:** whether the radio reports the active channel back is not yet confirmed. Until then, the node tracks the commanded channel and shows it in the UI.

A small adapter cable or board per radio family (connector, audio levels, opto-isolators for channel lines) keeps installations repeatable. Its design can be published under the project’s hardware licence.

**First card: RIM-Lite.** The RIM-Lite has no channel-select outputs, so with it the CM360 stays on one channel. Changing channel needs a card with channel outputs, such as the RIM-Maxtrac (below). The CM360 accessory pins and levels, taken from Motorola’s CM series basic service manual, and the planned cable are in [First test with a real radio](../first-radio-test.md). According to Repeater Builder’s drawings, the RIM-Lite V2 cuts PTT by itself about 1.1 s after USB traffic stops (calculated), a useful hardware backstop. An unpowered card, however, pulls the PTT line down to about 0.75 V, close to the level where the CM360 transmits, so the cable needs a Schottky diode in the PTT line. Repeater Builder’s RIM-Max v2 (drawing RB\_RIM\_Max\_v2) is a card for Motorola 16-pin and 20-pin connectors with the same chip, the same PTT cut-off and four channel-select outputs. A driver for the RIM-Maxtrac card, using two of these outputs to give the CM360 its 4 channels, is in development and so far tested only with a simulated card. The section [Changing channel with the RIM-Maxtrac](../manual/technical-manual.md#changing-channel-with-the-rim-maxtrac) of the technical manual has the wiring and the channel coding. The card has no isolation, and its drawing connects pin 9 to ground; on the CM360 pin 9 is the emergency input, so the cable design must take this into account.

## Selection criteria and next steps

**Criteria for choosing an interface**

1.  COS input and PTT output on CM108/CM119 HID GPIO, so one driver covers it.

2.  Isolated audio and control lines, or room to add isolation.

3.  At least 3 isolated outputs on the card for channel-select lines.

4.  Full-duplex audio, for repeaters later.

5.  Availability in Europe, price, and a vendor still shipping.

6.  Mechanical robustness: locking connectors, enclosure, no hand-soldered wires.

**Next steps**

- [ ] Buy one RA-series interface and one URI and bench-test them with a CM360.

- [ ] Confirm the CM360 accessory pin functions (squelch detect, channel select, audio levels) from the service documentation.

- [ ] Check that the chosen card has enough isolated outputs for channel select.

- [ ] Sketch the CM360 adapter cable or board.

**Open points**

- Does the CM360 report the active channel back on any pin?

- Is an own open interface board worth designing later, for isolation and lower cost per node?

## Sources

- [AllStarLink: radio connections and USB interfaces](https://allstarlink.github.io/adv-topics/radio-connections)

- [AIOC on GitHub](https://github.com/skuep/aioc)

- [Digirig Mobile product page](https://digirig.net/product/digirig-mobile/)

- [ICS PI-REPEATER-2X user manual](https://manuals.online/ics/computer-hardware/pi-repeater-2x/user-manual/17g84)

- [NW Digital Radio DRAWS](https://nwdigitalradio.com/products/draws™)

- [DL1COM SvxLink interface HAT](https://github.com/dl1com/c14_rpi_svxlink_if)

- [Raspberry Pi Codec Zero](https://www.raspberrypi.com/products/codec-zero/)
