# Radio node on an ESP32-S3: bench prototype

This firmware makes a small ESP32-S3 board an LFMconnect radio node for one radio. The control node needs no changes. The [feasibility study](../../docs/design/esp32-s3-feasibility-study.md) tells why and what comes after.

**This is for the bench only, and nothing here has run on a real board yet.** The network side has been tested in an emulator, with a simulated radio. The audio codec, the PTT guard and the levels come from data sheets and a circuit simulation. Use a dummy load, never an antenna, and do not leave a radio connected without somebody next to it.

## What it does

| Works, tested in the emulator | Not there yet |
| --- | --- |
| Enrolment with a normal enrolment code | Updates through the control node. The board is updated over USB |
| Encrypted links, speech and heartbeats over UDP, and over TCP when UDP is blocked | Locking the chip: the node's key can be read from a stolen board |
| PTT with the same rules as the Go radio node, and a time-out timer of 2 minutes | Channel lines and the tone squelch line |
| Talk time limits, levels and the fault report on the Management page | Its own name in the list of interface kinds |
| Safe time from the control node at each start | |

## What to buy

| Part | Notes |
| --- | --- |
| [Seeed XIAO W5500 Ethernet Adapter **V1.2**](https://www.seeedstudio.com/XIAO-W5500-Ethernet-Adapter-p-6472.html) | It comes with its XIAO ESP32-S3 Plus. Older versions have a wiring fault at the network chip and do not work with this firmware |
| [SparkFun WM8960 audio codec breakout](https://www.sparkfun.com/products/21772) (BOB-21772, with pins) | Other WM8960 boards differ. This one brings out a line input, and has a 24 MHz crystal and input capacitors |
| Pin strips, 2.54 mm: one of 9 pins and one of 10 | The maker does not say if the adapter has its pins soldered on. If it has only holes, solder these in |
| BC337 transistor, 3 Schottky diodes (BAT85) | |
| Resistors: 100 Ω, 1 kΩ, 2 × 4.7 kΩ, 10 kΩ, 47 kΩ | |
| Capacitors: 1 µF, 4.7 µF, 10 µF | |
| A red LED, a breadboard and short wires | The LED shows PTT without a radio |
| USB-C cable, network cable, multimeter | |

## Wiring

Open the case first: it has four small screws. The two rows of pins are inside.

**Then take off the jumper marked POE Enable, before you connect anything.** With the jumper on and a network port that gives power (PoE), the board feeds its 5 V straight into the computer on the USB cable. With it off, the power comes from USB alone, whatever the network port gives. To run the board on PoE later, unplug the USB cable first and then put the jumper back.

The pin names are those printed on the boards. This follows [Seeed's schematic](https://files.seeedstudio.com/wiki/xiao_w5500_poe/res/XIAO_POE_RJ45_V30_20260803.pdf); tell us if your board looks different. Keep the wires between the two boards under 10 cm.

### Audio codec

| WM8960 board | XIAO adapter | Chip pin |
| --- | --- | --- |
| VIN | 5V | |
| 3V3 | 3V3 | |
| GND | GND | |
| SDA | D4 | GPIO 5 |
| SCL | D5 | GPIO 6 |
| BCLK | D13 | GPIO 40 |
| DACLRC | D14 | GPIO 41 |
| DACDAT | D15 | GPIO 42 |
| ADCDAT | D3 | GPIO 4 |

ADCLRC stays unconnected.

### PTT guard

The guard keys the radio only while the program sends pulses. A pin that stays high or low does nothing, so a program that hangs or stops lets go of the radio. In a circuit simulation the radio was released 27 to 106 ms after the pulses stopped, depending on the radio's own pull-up.

1. Pin **D11** (GPIO 38) → 100 Ω → 1 µF → point **A**. If the capacitor has a polarity, plus goes to A.
2. Diode from GND to A, with its band towards A.
3. Diode from A to point **B**, with its band towards B.
4. 4.7 µF from B to GND, plus to B.
5. 4.7 kΩ from B to the base of the BC337. 47 kΩ from the base to GND.
6. Emitter to GND. The collector is **PTT**: it pulls the radio's PTT line to ground.

For the tests without a radio, connect the LED from 5V through 1 kΩ to the collector.

### Squelch

Pin **D12** (GPIO 39) goes through a diode to the radio's squelch line, with the band towards the radio. 10 kΩ goes from D12 to 3V3. The diode keeps higher voltages out of the chip.

### Radio

Do this only after the tests without a radio. The pins are for the Motorola CM360, as in the [first radio test](../../docs/first-radio-test.md), whose warnings apply here too.

| From | Through | CM360 pin |
| --- | --- | --- |
| Collector of the BC337 | Directly. Remove the LED | 3, PTT |
| HP_L on the codec board | 10 µF with plus towards the codec, then 4.7 kΩ | 2, microphone audio |
| LINPUT1 on the codec board | Directly | 11, receive audio |
| Squelch diode | Directly | 8, squelch |
| GND | Directly | 7, ground |

Never connect HP_L or OUT3 to ground. The radio, the board and the computer on the USB cable share one ground here, which can cause hum. The later board will isolate them.

## Install

1. Get the firmware. Every pull request and every change to `main` builds it: open the **ESP32-S3** job in GitHub Actions and download **lfm-node-esp32s3**. Or [build it yourself](#build).
2. Install [esptool](https://github.com/espressif/esptool/releases), connect the USB cable and write a new board:

   ```sh
   esptool --chip esp32s3 write-flash 0x0 lfm-node-esp32s3-new-board.bin
   ```

   If it finds no board, hold **BOOT** on the XIAO while you connect the cable. To update a board and keep its enrolment, write only the program:

   ```sh
   esptool --chip esp32s3 write-flash 0x20000 lfm-node-esp32s3-program.bin
   ```

3. Connect the network cable. Open the board's serial port with any terminal program, such as PuTTY. The speed does not matter. Press Enter to see the commands. The board does not show what you type.
4. On the Management page, add a radio node and copy its enrolment code. Type `enrol`, a space and the code. The board enrols and starts again.
5. Add a radio on the node, in a **TEST** talkgroup. Choose the card **ESP32-S3 bench interface** and the kind **Other CM108/CM119 card**, because the control node does not know this board by name yet.

`status` shows how the node is doing, with the processor load.

## Bench test

Write down each result. The first five need no radio.

| Step | Pass |
| --- | --- |
| 1. Start the board and restart it ten times | The LED never lights |
| 2. **Test transmission** on the Management page | The LED lights for 5 seconds and goes out |
| 3. Hold the talk button, and meanwhile type `fault crash`, then `fault hang`, then pull the network cable, then the codec's SDA wire | The LED goes out each time: at once for the first two, within 1 second for the cable, and within 2 seconds for the wire |
| 4. Join HP_L to LINPUT1 through 10 µF and 10 kΩ, and choose **Test transmission** | The received sound on the Management page rises clearly while the LED is on |
| 5. Play music or speech from a phone's headphone output into LINPUT1 and GND, and join D12 to GND through its diode | You hear it clearly in the talkgroup. `status` shows under 70 % load on both processors, and no frames that came too late |
| 6. The radio with a dummy load: parts B and C of the [first radio test](../../docs/first-radio-test.md) | As told there |
| 7. Leave it running for a week, with a few calls each day and the radio **off** at night | No restarts. The report on the Management page shows how long it has been running and the lowest free memory |

If a step fails, send the output of `status` and what the console showed.

## Build

With Docker, from the top folder of the repository:

```sh
docker run --rm -v "$PWD:/lfm" -w /lfm espressif/idf:v6.1.1 firmware/esp32-s3/build.sh board
```

The result is in `build/board/out`. The pins and the time-out timer are settings in `main/Kconfig.projbuild`.

## How it is built and tested

- `core/` has everything that needs no hardware: the PTT rules, packets, speech order and enrolment codes. `go test -run ESP32 ./internal/node` gives it and the Go radio node the same input, and both must do the same. **A change to one must be made in the other.**
- `main/` has the rest. `port_board.c` is the real hardware and `port_sim.c` a simulated radio, and a build has only one of them.
- `internal/control/esp32_test.go` runs the simulated kind in Espressif's emulator against this repository's control node. GitHub Actions does it for every change.

Three tasks share the work. The audio loop follows the codec's clock. The guard checks the PTT rules every 10 ms and never waits for the network or the codec. The link task does the network and the speech coding. PTT pulses come from a timer interrupt, which stops by itself 60 ms after the guard last allowed them.

The board has no clock that runs without power, and certificates need the time. At each start it therefore asks the control node. It checks the control node's certificate, and leaves out only its dates. It then takes the time from the answer, but never one from before the firmware was built, or more than a day before a time that it has seen.

## Licences

Our source code here is under GPL-2.0-or-later, like the rest of LFMconnect. The finished firmware contains wolfSSL (GPLv3) and ESP-IDF (Apache-2.0), so **the finished firmware can only be passed on under GPLv3**. This exception is for this firmware alone: see [CONTRIBUTING](../../CONTRIBUTING.md#dependencies-and-licences) and the [list of parts](../../docs/dependencies.md#esp32-s3-firmware).
