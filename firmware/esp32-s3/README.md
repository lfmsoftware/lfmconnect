**English** | [Suomi](README.fi.md)

# Radio node on an ESP32-S3: bench prototype

This firmware makes a small ESP32-S3 board an LFMconnect radio node for one radio. The control node needs no changes. The [feasibility study](../../docs/design/esp32-s3-feasibility-study.md) tells why and what comes after.

**This is for the bench only, and nothing here has run on a real board yet.** The network side has been tested in an emulator, with a simulated radio. The audio codec, the PTT guard and the levels come from data sheets and a circuit simulation. Use a dummy load, never an antenna, and do not leave a radio connected without somebody next to it.

## What it does

| Works, tested in the emulator | Not there yet |
| --- | --- |
| Enrolment with a normal enrolment code | Updates through the control node. The board is updated over USB |
| Encrypted links, speech and heartbeats over UDP, and over TCP when UDP is blocked | Locking the chip: the node's key can be read from a stolen board |
| PTT with the same rules as the Go radio node, a time-out timer of 2 minutes, and a rest after 20 minutes on the air in all | Channel lines and the tone squelch line |
| Talk time limits, levels and the fault report on the Management page | Its own name in the list of interface kinds |
| Safe time from the control node at each start | |

## What to buy

| Part | Notes |
| --- | --- |
| [Seeed XIAO W5500 Ethernet Adapter **V1.2**](https://www.seeedstudio.com/XIAO-W5500-Ethernet-Adapter-p-6472.html) | It comes with its XIAO ESP32-S3 Plus. Older versions have a wiring fault at the network chip and do not work with this firmware |
| [Teensy 4 Audio Shield, Rev D](https://www.pjrc.com/store/teensy3_audio.html) (SparkFun DEV-15845) | The audio codec, an SGTL5000. Rev D2 works too. No Teensy is needed. It comes without pins |
| Pin strips, 2.54 mm: about 60 pins | To solder into the audio shield, and into the adapter if it has only holes. Its maker does not say |
| BC337 transistor, 3 Schottky diodes (BAT85) | |
| Resistors: 100 Ω, 1 kΩ, 4.7 kΩ, 3 × 10 kΩ, 47 kΩ | |
| Capacitors: 1 µF, 4.7 µF | |
| A red LED, a breadboard and short wires | The LED shows PTT without a radio |
| USB-C cable, network cable, multimeter, soldering iron | |

Checked on 24 December 2026: the adapter was in stock at [BerryBase](https://www.berrybase.de/en/seeed-studio-xiao-w5500-v1.2-ethernet-adapter-esp32-s3-plus-poe-rj45-10-100mbps-5v), the audio shield at [Electrokit](https://www.electrokit.com/en/teensy-4.0-audio-board), and the diodes at [Partco](https://partco.shop/product/schottky-diode-0-2a-30v-5ns-10042).

## Wiring

Open the case first: it has four small screws. The two rows of pins are inside.

**Then take off the jumper marked POE Enable, before you connect anything.** With the jumper on and a network port that gives power (PoE), the board feeds its 5 V straight into the computer on the USB cable. With it off, the power comes from USB alone, whatever the network port gives. To run the board on PoE later, unplug the USB cable first and then put the jumper back.

The pin names are those printed on the boards. This follows [Seeed's schematic](https://files.seeedstudio.com/wiki/xiao_w5500_poe/res/XIAO_POE_RJ45_V30_20260803.pdf); tell us if your board looks different. Keep the wires between the two boards under 10 cm.

### Audio codec

The names are those on the back of the audio shield. Its holes 7 and 8 have no number: they are between 6 and 9.

| Audio shield | XIAO adapter | Chip pin |
| --- | --- | --- |
| 3V | 3V3 | |
| G, next to 3V | GND | |
| 18 (SDA) | D4 | GPIO 5 |
| 19 (SCL) | D5 | GPIO 6 |
| 23 (MCLK) | D17 | GPIO 13 |
| 21 (BCLK) | D13 | GPIO 40 |
| 20 (LRCLK) | D14 | GPIO 41 |
| 7 (DIN), next to 6 | D15 | GPIO 42 |
| 8 (DOUT), next to 9 | D3 | GPIO 4 |

Leave the shield's 5V hole empty. The sound goes through the holes marked **LINE IN** and **LINE OUT**. They have capacitors on the board. Do not use the headphone socket: its ground, VGND, must never touch GND.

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
| LINE OUT L on the audio shield | 10 kΩ | 2, microphone audio |
| LINE OUT R on the audio shield | 10 kΩ, to the same pin | 2, microphone audio |
| LINE IN L on the audio shield | Directly | 11, receive audio |
| Squelch diode | Directly | 8, squelch |
| GND | Directly | 7, ground |

Both outputs carry the same sound. Together they give the radio about 90 mV at full level, and the codec allows no less than 10 kΩ on each. The radio, the board and the computer on the USB cable share one ground here, which can cause hum. The later board will isolate them.

## Install

1. Get the firmware. Every pull request and every change to `main` builds it: open the **ESP32-S3** job in GitHub Actions and download **lfm-node-esp32s3**. For the bench test, take **lfm-node-esp32s3-bench** instead, whose files have `-bench` in their names. It also has the commands `fault crash` and `fault hang`, which stop the program on purpose. Or [build it yourself](#build).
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

`forget` erases the enrolment and the key, for example before you give the board away.

If you enrolled a board with a firmware from 24 December 2026 or before, type `forget` after the update and enrol it again with a new code. Those versions made the key before the chip's noise source for random numbers was on.

`status` shows how the node is doing, with the processor load.

## Bench test

Install the bench firmware for this, and the normal one after step 6. Write down each result. The first five steps need no radio.

| Step | Pass |
| --- | --- |
| 1. Start the board and restart it ten times | The LED never lights |
| 2. **Test transmission** on the Management page | The LED lights for 5 seconds and goes out |
| 3. Hold the talk button, and meanwhile type `fault crash`, then `fault hang`, then pull the network cable, then the codec's SDA wire | The LED goes out each time: at once for the first two, within 1 second for the cable, and within 2 seconds for the wire |
| 4. Join LINE OUT L to LINE IN L with a wire, and choose **Test transmission** | The received sound on the Management page rises clearly while the LED is on |
| 5. Play music or speech from a phone's headphone output into LINE IN L and G, and join D12 to GND through its diode | You hear it clearly in the talkgroup. `status` shows under 70 % load on both processors, and no frames that came too late |
| 6. The radio with a dummy load: parts B and C of the [first radio test](../../docs/first-radio-test.md) | As told there |
| 7. Leave it running for a week, with a few calls each day and the radio **off** at night | No restarts. The report on the Management page shows how long it has been running and the lowest free memory |

If a step fails, send the output of `status` and what the console showed.

## Build

With Docker, from the top folder of the repository:

```sh
docker run --rm -v "$PWD:/lfm" -w /lfm espressif/idf:v6.1.1 firmware/esp32-s3/build.sh board
```

The result is in `build/board/out`. `bench` instead of `board` makes the firmware for the bench test, in `build/bench/out`. The pins and the time-out timer are settings in `main/Kconfig.projbuild`.

## How it is built and tested

- `core/` has everything that needs no hardware: the PTT rules, packets, speech order and enrolment codes. `go test -run ESP32 ./internal/node` gives it and the Go radio node the same input, and both must do the same. **A change to one must be made in the other.**
- `main/` has the rest. `port_board.c` is the real hardware and `port_sim.c` a simulated radio, and a build has only one of them.
- `internal/control/esp32_test.go` runs the simulated kind in Espressif's emulator against this repository's control node. GitHub Actions does it for every change.
- `test/check.sh` needs no ESP-IDF. It builds the network and radio code as a program for Linux, with clang's checks for memory errors and undefined behaviour. The same `esp32_test.go` runs that program against the control node, and `esp32_tls_test.go` against false ones. The script also feeds four parts of the code with millions of damaged messages. GitHub Actions does all this for every change too:

  ```sh
  firmware/esp32-s3/test/check.sh build
  firmware/esp32-s3/test/check.sh fuzz 30
  LFM_ESP32_NODE=$PWD/firmware/esp32-s3/build/test/node/node go test -run ESP32 ./internal/control
  ```

Three tasks share the work. The audio loop follows the sound clock, which the ESP32-S3 makes for the codec. The guard checks the PTT rules every 10 ms and never waits for the network or the codec. The link task does the network and the speech coding. PTT pulses come from a timer interrupt, which stops by itself 60 ms after the guard last allowed them.

The board has no clock that runs without power, and certificates need the time. At each start it therefore asks the control node. It checks the control node's certificate, and leaves out only its dates. It then takes the time from the answer, but never one from before the firmware was built, or more than a day before one that it has stored. It stores a time only after a normal sign-in, which proves that the certificates are good at that time. If it cannot sign in, it asks for the time again.

## Licences

Our source code here is under GPL-2.0-or-later, like the rest of LFMconnect. The finished firmware contains wolfSSL (GPLv3) and ESP-IDF (Apache-2.0), so **the finished firmware can only be passed on under GPLv3**. This exception is for this firmware alone: see [CONTRIBUTING](../../CONTRIBUTING.md#dependencies-and-licences) and the [list of parts](../../docs/dependencies.md#esp32-s3-firmware).
