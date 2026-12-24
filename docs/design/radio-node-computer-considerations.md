**English** | [Suomi](../fi/design/radio-node-computer-considerations.md)

# LFMconnect: radio node computer considerations

Version 0.3 · Dec 22, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Summary

Use the Dell Wyse 3040 (2 GB RAM, 16 GB flash) for the first Motorola CM360 test node and, if it passes the bench tests below, for indoor pilot sites. Use an industrial computer at unheated mast sites and in vehicles, because Dell rates the Wyse 3040 for only 10 to 40 °C.

If more used computers are needed, buy the Fujitsu Futro S740 first. It is sold in volume in Germany for about 45 to 75 €, and its memory and storage can be replaced. The Dell Wyse 5070 is the second choice, and the better one where a serial port is needed.

This assessment is based on published specifications and other users’ reports. No unit has been tested yet.

## What the node computer must provide

| Need | Detail | Why |
|---|---|---|
| Processing | One radio’s audio coding, encryption and the node software | Light load; continuous operation matters more than speed |
| Storage | Soldered or industrial flash with room for two system images | Updates with automatic rollback; no SD card |
| USB | At least one port for the radio interface card, one spare | The card handles audio, PTT, squelch and channel select |
| Network | Wired Ethernet; optional LTE/5G modem | Main link and backup |
| Unattended recovery | Starts when power returns, reboots reliably, hardware watchdog | Nobody is on site to press a button |
| Power | Runs from the site’s supply, or through a regulator | Shared 12 V supply with the radio |
| Environment | Temperature rating that matches the site | Finnish winter at unheated sites |
| Linux support | Works with a standard Linux kernel | Simple system image and long-term security updates |

## Dell Wyse 3040 assessment

The Wyse 3040 meets the needs of an indoor node. Its limits are temperature and an unconfirmed hardware watchdog.

| Area | Wyse 3040 | Assessment |
|---|---|---|
| Processor | Intel Atom x5-Z8350, four cores, 1.44 GHz | Expected to be ample for one radio; confirm in the prototype |
| Memory | 2 GB, soldered | Expected to be enough for a node without a desktop |
| Storage | 16 GB flash, soldered | Room for two system images; keep logs in RAM to limit wear |
| USB | One USB 3 and three USB 2.0 ports | Enough for a radio interface card and an LTE modem |
| Network | Gigabit Ethernet | Good |
| Power use | [About 5 W running](https://parkytowers.me.uk/thin/wyse/3040), fanless | Good |
| Power input | [5 V on early units, 12 V on later ones](https://etherham.com/wyse-3040-allstarlink-2026-update/) | Needs a regulated supply; not for a raw vehicle or battery feed |
| Temperature | [10 to 40 °C](https://media.bechtle.com/asrc/180712/1c4b3d4ee288fc9434f5175bf56070570/c3/-/5d41d7d6adf14fcd8cced10231af3ff2/thin-client-dell-wyse-3040-2-16gb-thinos-data-sheet-1) | Heated indoor sites only |
| Control pins | No GPIO header found in the specifications | Not a drawback: the radio interface card handles radio control |
| Watchdog | [None active in one project’s Ubuntu-based image](https://github.com/reliaburger/reliaburger/issues/2582) | Unconfirmed; test, or add an external watchdog |
| Linux | Runs Debian, with the fixes listed below | Good; radio amateurs [run AllStarLink nodes on it](https://etherham.com/wyse-3040-allstarlink-2026-update/) |

**Radio control.** A dedicated radio interface card handles audio, PTT, squelch and channel select. The node computer’s own GPIO pins are not used, so any computer with a free USB port can work with a USB card. An interface card built as a Raspberry Pi HAT is also being considered. A HAT would fit only Raspberry Pi based nodes, not the Wyse 3040 or other thin clients. The options are compared in the radio interface considerations.

**Audio noise.** One user reported [transmit buzz with a USB radio board](https://etherham.com/wyse-3040-allstarlink-2026-update/) on a Wyse 3040, possibly from the power supply. Isolated audio lines and a clean supply should be part of the first test.

**Transmitter time-out.** The hard limit on transmit time must not depend on this computer alone. Set the CM360’s own time-out timer as well, so a frozen node cannot hold the transmitter on.

## Required setup for a Wyse 3040 node

1.  **Check the supply label** on the unit and the power brick. The 5 V and 12 V plugs look similar, and 12 V may destroy a 5 V unit.

2.  **Update the BIOS** from Dell’s site and set a new BIOS password.

3.  **Set AC Recovery to “Power On”.** The [default is “Power Off”](https://www.dell.com/support/manuals/en-us/wyse-3040-thin-client/3040_ug/power-management-screen-options?guid=guid-860462da-061c-4321-a9d6-bd76dfb2cc3a&lang=en-us), which leaves the node off after a power cut.

4.  **Check the clock battery.** Units from around 2017 [often need a new one](https://etherham.com/wyse-3040-allstarlink-2026-update/). A wrong clock can stop the node’s certificates from being accepted.

5.  **Install the boot loader in the fallback path** EFI/BOOT/BOOTX64.EFI, where the [Wyse firmware looks for it](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml).

6.  **Blacklist the dw_dmac and dw_dmac_core drivers.** Without this, Linux [can hang on reboot](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml), and a remote update could strand the node.

7.  **Limit flash writes:** read-only system, logs in RAM and sent to the control cluster, no swap partition.

Steps 5 to 7 belong in the node’s system image, so that every unit gets them automatically.

## Alternatives on the used market

Four other fanless thin clients suit an indoor node. The Futro S740 and Wyse 5070 are the best matches: both have four processor cores and replaceable memory and storage. The prices are single listings seen on 21 to 22 December 2026, not market averages.

| Model | Processor | Memory and storage | Power input | Rated temperature | Used price and supply |
|---|---|---|---|---|---|
| Dell Wyse 3040 | Atom x5-Z8350, 4 cores | 2 GB and 8 or 16 GB, both soldered | 5 V or 12 V | 10 to 40 °C | [27 to 68 USD](https://www.ebay.com/shop/dell-wyse-3040?_nkw=dell+wyse+3040); 101 results on eBay.com |
| [Fujitsu Futro S740](https://www.parkytowers.me.uk/thin/Futro/s740/) | Celeron J4105, 4 cores | One memory slot, M.2 SATA drive | 20 V adapter; board data sheet says 8 to 24 V | [10 to 35 °C](https://www.karma-group.ru/upload/iblock/8ad/FUTRO%20S740.pdf) | [45 to 75 €](https://www.ebay.de/shop/fujitsu-futro?_nkw=fujitsu+futro) on eBay.de, one listing with 266 sold; [60 to 70 €](https://www.ram-koenig.de/refurbished-thin-clients/) from a German refurbisher |
| [Dell Wyse 5070](https://www.parkytowers.me.uk/thin/wyse/5070/) | Celeron J4105 or Pentium J5005, 4 cores | Two memory slots, soldered flash and M.2 SATA slot | 19.5 V | [0 to 40 °C](https://dl.dell.com/topicspdf/wyse-5070-thin-client_users-guide_en-us.pdf) | [75 €](https://www.ram-koenig.de/refurbished-thin-clients/) in Germany; [from 55 GBP](https://www.ebay.co.uk/shop/dell-wyse-5070?_nkw=dell+wyse+5070) on eBay UK |
| [HP t430](https://www.parkytowers.me.uk/thin/hp/t430/) | Celeron N4000 or N4020, 2 cores | 2 or 4 GB and 16 or 32 GB, all soldered | 19.5 V | [10 to 40 °C](https://content.etilize.com/Additional-pdf4/1066934993.pdf) | [58 €](https://computershop.eu/used-pc-hp-t430-thin-client-intel-celeron-n4000-1-10-2-60ghz-2gb-ddr4-16gb-ssd) from one EU shop |
| [HP t640](https://www.parkytowers.me.uk/thin/hp/t640/) | Ryzen R1505G, 2 cores | Two memory slots, M.2 drive | 19.5 V | [10 to 40 °C](https://h20195.www2.hp.com/v2/GetDocument.aspx?docname=c06392258) | [175 to 206 GBP](https://www.ebay.co.uk/shop/hp-t640-thin-client?_nkw=hp+t640+thin+client) on eBay UK |

- **Futro S740:** the first choice for buying more units. Its wide input range could suit a regulated 12 V supply directly, but this must be tested. A serial port and a TPM 2.0 security chip were options, so check each listing.

- **Wyse 5070:** the most flexible. It has a serial port as standard, many USB ports, and the only rating here that reaches 0 °C. Debian 13 [has been installed without issues](https://www.parkytowers.me.uk/thin/wyse/5070/linux.shtml). TPM is optional.

- **HP t430:** close to the Wyse 3040 in concept, with no upgrade path, so it adds little.

- **HP t640:** faster than a radio node needs and priced accordingly. All units include TPM 2.0.

**Power.** The Dell 5070 and both HP models use 19.5 V adapters. Sharing a 12 V supply with the radio would need a step-up converter, which is one more part to fail and a possible source of audio noise.

**Older models to avoid.** The Futro S920 is cheap (from about 15 €), but it is an older generation with DDR3 memory and gives no benefit to a new design.

**Buying advice.** Choose one model for the whole pilot and buy a few spares at the same time, because used supply can dry up. Confirm that the power adapter is included, since many listings leave it out. Purchases from the UK or USA can add import VAT and customs costs.

All of these computers work with a USB radio interface card. None is rated for frost.

## Alternatives for harsher sites

For cabinets and cold technical rooms, study a Raspberry Pi Compute Module in an industrial enclosure first. For unheated mast sites, choose a computer rated to −40 °C. The products below are examples of each class, not selected models.

| Option | Temperature | Power input | Radio interface card and watchdog | Best use |
|---|---|---|---|---|
| Dell Wyse 3040 | 10 to 40 °C | 5 V or 12 V regulated | USB card; watchdog unconfirmed | Lab and indoor pilot |
| Industrial computer with Compute Module 5, e.g. [PiLink PL-R5](https://www.cnx-software.com/2026/02/11/pilink-pl-r5-r5m-series-ip20-ip65-industrial-pcs-powered-by-raspberry-pi-cm5/) | −20 to 60 °C | 9 to 40 V DC | USB card, or possibly a HAT on the internal 40-pin header; hardware watchdog | Technical rooms, cabinets, 12 or 24 V sites |
| Fanless industrial PC, e.g. [Cincoze DA-1200](https://www.cnx-software.com/2024/04/01/cincoze-da-1200-fanless-industrial-embedded-computer-intel-n97-cpu-40-to-70c-temperature-range/) | −40 to 70 °C | 9 to 48 V DC | USB card; hardware watchdog | Unheated mast sites |

For the coldest sites on Raspberry Pi hardware, Compute Module 4 has [variants rated from −40 °C](https://www.raspberrypi.com/news/new-extended-temperature-range-for-compute-module-4/). Standard Compute Module 5 is [rated from −20 °C](https://pip-assets.raspberrypi.com/categories/944-raspberry-pi-compute-module-5/documents/RP-008181-DS-10-cm5-product-brief.pdf). The enclosure, power supply and radio interface need the same rating as the computer.

The node software should build for both Intel/AMD (x86-64) and ARM (arm64), so that a site can use either type.

## Bench tests

Use the Wyse 3040, or any alternative, in the indoor pilot only if it passes these tests. The pass limits are proposals.

| Test | Method | Pass |
|---|---|---|
| Reboot | 50 remote reboots in a row | Returns to the network every time |
| Power cut | 20 cuts at random moments, some during an update | Starts by itself, no damaged system |
| Watchdog | Force a full system hang | Restarts without help |
| Transmitter time-out | Freeze the node while it is transmitting | The radio stops transmitting by itself |
| Audio | CM360 through the USB interface, receive and transmit | No audible buzz or dropouts |
| Channel switching | Step through every programmed channel 100 times | Correct channel every time |
| Load and heat | One week of continuous running with regular audio | No restarts, no overheating slowdown |
| Update and rollback | Install a deliberately broken update | Returns to the previous version by itself |

## Open points

- Are the ordered units 5 V or 12 V versions, and which year are they from?

- Does the hardware watchdog work under Debian? If not, which external watchdog is suitable?

- Does the Wyse 3040 have a security chip (TPM) that can protect the node’s identity keys?

- Which pilot sites are heated indoor rooms, and which need an industrial computer?

<!-- -->

- Does a Futro S740 run reliably from a regulated 12 V supply? Buy one unit to test beside the Wyse 3040.

## Sources

- [Dell Wyse 3040 data sheet (Bechtle)](https://media.bechtle.com/asrc/180712/1c4b3d4ee288fc9434f5175bf56070570/c3/-/5d41d7d6adf14fcd8cced10231af3ff2/thin-client-dell-wyse-3040-2-16gb-thinos-data-sheet-1)

- [Dell Wyse 3040 user guide: power management](https://www.dell.com/support/manuals/en-us/wyse-3040-thin-client/3040_ug/power-management-screen-options?guid=guid-860462da-061c-4321-a9d6-bd76dfb2cc3a&lang=en-us)

- [Parky Towers: Wyse 3040 hardware](https://parkytowers.me.uk/thin/wyse/3040) and [Linux notes](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml)

- [EtherHam: AllStarLink on a Wyse 3040, 2026 update](https://etherham.com/wyse-3040-allstarlink-2026-update/)

- [Reliaburger: watchdog finding on a Wyse 3040](https://github.com/reliaburger/reliaburger/issues/2582)

- [Raspberry Pi Compute Module 5 product brief](https://pip-assets.raspberrypi.com/categories/944-raspberry-pi-compute-module-5/documents/RP-008181-DS-10-cm5-product-brief.pdf)

- [Raspberry Pi: Compute Module 4 extended temperature range](https://www.raspberrypi.com/news/new-extended-temperature-range-for-compute-module-4/)

- [CNX Software: PiLink PL-R5](https://www.cnx-software.com/2026/02/11/pilink-pl-r5-r5m-series-ip20-ip65-industrial-pcs-powered-by-raspberry-pi-cm5/) and [Cincoze DA-1200](https://www.cnx-software.com/2024/04/01/cincoze-da-1200-fanless-industrial-embedded-computer-intel-n97-cpu-40-to-70c-temperature-range/)

<!-- -->

- Used-market models: the specification and price sources are linked in the table and notes of that section
