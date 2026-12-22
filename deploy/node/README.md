# Installing a radio node

Each release has two ready-made images. They contain everything the radio node
needs, and nodes installed from them keep themselves up to date:

| File | For |
| --- | --- |
| `lfmconnect-node-pc_VERSION.img.xz` | A USB stick that installs small x86-64 computers with UEFI, such as the Dell Wyse 3040, Dell Wyse 5070 and Fujitsu Futro S740. The disk needs at least 8 GB |
| `lfmconnect-node-rpi_VERSION.img.xz` | A memory card for the Raspberry Pi 4 or 5. It needs at least 8 GB |

**They have been tried only in virtual machines**, and what the Raspberry Pi does
before Linux starts not even there. [How the images work](image/README.md) lists what still needs
real hardware.

The first supported radio interface card is the Repeater Builder RIM-Lite. It has
not been tried with real hardware yet. Do
[the first test](../../docs/first-radio-test.md) with a dummy load.

## 1. Get an enrolment code

In the web dispatcher, open **Management**, add a radio node and save the code. The
file is named `lfmconnect-enrol.txt`. The code works once, for 7 days. Keep it
secret until then.

## 2a. Write the image

1. Install [Raspberry Pi Imager](https://www.raspberrypi.com/software/) on your
   computer. It can write both images. There is no need to unpack the file.
2. Choose **Use custom** as the operating system, and the image file. Choose the
   USB stick or the memory card. **Everything on it is erased.** If Imager offers
   to change settings, answer **No**.
3. Take the stick or card out and put it back in. A small drive named
   **LFMCONNECT** appears. If Windows wants to format another part of it, answer
   **Cancel**.
4. Copy `lfmconnect-enrol.txt` to the drive LFMCONNECT, and eject it.

The stick can be used again for the next node, with a new code. The code is
deleted from the stick or card when the node has taken it over.

## 2b. Raspberry Pi

Put the card in, connect the network cable, then the power. The node shows as
online after a few minutes. A screen shows how it is doing, but is not needed.

**If a Raspberry Pi 4 does not start**, the start program on its board may be older than
25 November 2022. Update it once: in Raspberry Pi Imager, choose **Misc utility
images**, **Bootloader**, **SD Card Boot**, and write that to a card. Start the Pi with
it, wait until the green light blinks evenly, and put the radio node's card back.

## 2c. Small computer

1. Connect a screen, a keyboard and the network cable, and put the stick in.
2. In the computer's setup (on a Dell, press F2 while it starts), make it turn on by
   itself when the power returns. Dell calls this *AC Recovery: Power On*.
3. Start from the stick (on a Dell, press F12 and choose the stick). Secure Boot
   can stay on.
4. The screen names the disk that will be erased. Check it, type `ERASE` and press
   Enter. Anything else changes nothing.
5. When the screen says so, press Enter, wait until the computer is off, take the
   stick out and turn the computer on. The node shows as online after a minute or
   two. The screen and keyboard are not needed any more.

## 2d. Existing Debian 13 or Raspberry Pi OS (64-bit)

A node installed like this does not update itself.

```sh
sudo install -D -m 0600 lfmconnect-enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb   # or amd64
```

## 3. Add the radios

When the node is online, connect the interface card. In **Management**, choose
**Refresh**, then **Add a radio** on the node. Choose the card, the talkgroup and
the levels. A node can have several radios, each with its own card. Until a radio
has been added, the node cannot transmit.

To try a node without a card, on an existing Debian, put `LFM_OPTIONS=-sim-parrot` in
`/etc/lfmconnect/node.env` and restart it. It then offers one simulated card.

## Looking after it

- Everyday matters, and updates of nodes installed from an image: on the Management page.
- Replace a broken node: choose **Replace node** in the web dispatcher and
  install the new computer with the new code.

On an existing Debian or Raspberry Pi OS:

- Log: `sudo journalctl -fu lfm-node`
- Settings: `/etc/lfmconnect/node.env`. Radios and levels are on the Management page.
- Interface cards found: `lfm-node -cards`
- Update: install the newer package the same way.

[How the images work](image/README.md) tells how to sign in on a node that was
installed from an image, to find a fault.
