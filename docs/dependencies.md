**English** | [Suomi](fi/dependencies.md)

# Dependencies and licences

LFMconnect is under GPL-2.0-or-later, and everything below fits it. The one
exception is the [ESP32-S3 firmware](#esp32-s3-firmware).

Every direct dependency that ends up in our programs, with its licence. The
rules are in [CONTRIBUTING.md](../CONTRIBUTING.md#dependencies-and-licences).

| Dependency | Used for | Licence |
| --- | --- | --- |
| Go standard library | Everything | BSD-3-Clause |
| github.com/pion/webrtc, ice, rtp, transport | Audio for browsers and phone apps | MIT |
| github.com/pion/opus | Opus encoding and decoding in the radio node and the phone apps | MIT |
| github.com/coder/websocket | Links to browsers, phone apps and radio nodes | ISC |
| go.etcd.io/bbolt | Database file | MIT |
| golang.org/x/crypto | Password hashing, Let's Encrypt certificates and encryption of radio nodes' audio | BSD-3-Clause |
| rsc.io/qr | QR codes | BSD-3-Clause |

The packages that these bring along are MIT or BSD too. Checked on 22 December
2026, for everything that is compiled into the two programs and the Android app.

The control node image has the licence texts in `/licences`, and the radio node
package in `/usr/share/doc/lfm-node`. `deploy/licences.sh` collects them.

The Android app adds gomobile's connecting code (golang.org/x/mobile,
BSD-3-Clause) and nothing else. It uses only what is part of Android itself: no
AndroidX, Jetpack Compose, Kotlin or Google Play services, because those are
Apache-2.0 or closed. Android's build tools add libraries by themselves
sometimes, so `android/app/build.gradle.kts` stops the build if there are any.

## Radio node images

The images for the USB stick and the Raspberry Pi's memory card are Debian 13 with
our `lfm-node` package. Debian's packages, such as Linux, GRUB, systemd and RAUC, are
separate programs under their own licences, which are in `/usr/share/doc` on the node.
Some parts are not free software, but may be passed on unchanged: firmware for Realtek
network chips and updates for processors (Debian's `non-free-firmware`), Raspberry
Pi's boot firmware, and the firmware of its Wi-Fi chips.
`packages.txt` in each release lists all packages. [The images' page](../deploy/node/image/README.md#build-them-yourself)
tells where their source code is.

## ESP32-S3 firmware

The source code in `firmware/esp32-s3` is ours, under GPL-2.0-or-later. **The finished
firmware can only be passed on under GPLv3**, because of the parts below. This is an
[exception](../CONTRIBUTING.md#dependencies-and-licences) for this firmware alone.
`get-deps.sh` there fetches the first three, each pinned to a commit.

| Part | Used for | Licence |
| --- | --- | --- |
| wolfSSL 5.9.6 | Encrypted links with Ed25519 certificates | GPL-3.0 |
| libopus 1.6.1 | Opus encoding and decoding | BSD-3-Clause |
| esp-eth-drivers | Driver for the network chip W5500 | Apache-2.0 |
| ESP-IDF 6.1.1 | Everything around the chip | Apache-2.0 |
| FreeRTOS, lwIP, newlib and the Xtensa HAL, in ESP-IDF | Tasks, network and C library | MIT and BSD |

The Xtensa HAL (`libxt_hal.a`) comes compiled from the maker of the processor.
ESP-IDF's list of licences gives it as MIT. Only one of its functions, which saves
processor registers, ends up in the firmware. No Wi-Fi or Bluetooth code is included.
The build puts the licence texts beside the firmware.

## Logo

The letters in the logo are outlines from the typeface Inter (SIL Open Font
License). That licence covers the font file, not pictures made with it, and no
font file is included.

## Development tools

These run during development and are not part of our programs, so their licences
do not limit ours: golangci-lint, govulncheck, GitHub Actions, gomobile, Gradle,
the Android Gradle plugin, and the Android SDK and NDK. Gradle's start scripts
and `gradle-wrapper.jar` (Apache-2.0) are in `android/`, but not in the app.
