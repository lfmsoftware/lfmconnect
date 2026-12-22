# LFMconnect: radio node admin guide

Version 0.3 · 22 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A radio node is a small computer next to a radio. It connects the radio to LFMconnect over the internet. As a radio node admin you add radio nodes, help get them installed and replace them when they break.

**About this version.** The test version has only a **simulated radio**. You can practise every step here, but you cannot connect a real radio yet. The whole installation has been tested in a virtual machine, but **not yet on a real Wyse 3040 or started from a real USB stick**. In the test version, only the first cluster manager has the radio node admin's rights.

## How a radio node works

- The node contacts the control node by itself. The site needs only an ordinary internet connection, with no open ports.
- One radio node belongs to one talkgroup. It takes its network type, such as RHA68, from the talkgroup.
- The node transmits only while it has a working connection. If the connection breaks, it stops within about a second.
- The node ends any transmission after 2 minutes.

## Add a radio node

The talkgroup must exist first.

1. Sign in and choose **Management**.
2. Find **Add a radio node**. Type a name that tells where the radio is, for example `Hilltop`.
3. Choose the talkgroup. The test version cannot change the name or the talkgroup later, so check both.
4. Choose **Add and make a code**.
5. Choose **Save as a file** to save the enrolment code.

![An example of an enrolment code](images/enrolment-code.png)

*This code is only an example, from a test cluster that no longer exists. The QR code holds the same text.*

The code works once, for 7 days. Until it is used, anyone who has it could connect their own computer as this radio, so send it privately. If it expires or gets into the wrong hands, choose **New code**. The old code then stops working.

## Install the node

There are two ways. Both need the radio node package from the project.

### A new computer without an operating system

This is for ordinary (x86-64) computers, such as the Dell Wyse 3040. You prepare a USB stick, and the person at the site only starts the computer from it.

**Prepare the stick** on a Linux computer that has `xorriso` and `openssl`:

1. Download the Debian 13 *netinst* image for amd64 from [debian.org](https://www.debian.org/distrib/), and check it as the page describes.
2. Make the installer in the project's folder:

```sh
deploy/node/make-installer.sh -i debian-13-amd64-netinst.iso \
    -d lfm-node_VERSION_amd64.deb -e lfmconnect-enrol.txt -n hilltop
```

3. Write down the administrator password that it prints, and keep it safe.
4. Copy the image to the stick. This erases the stick, so check the device name first:

```sh
sudo dd if=lfm-node-installer.iso of=/dev/sdX bs=4M conv=fsync status=progress
```

**At the site:**

1. Connect the network cable. The network must give addresses automatically (DHCP).
2. In the computer's BIOS settings, set it to turn on when power returns, often called *AC Recovery*.
3. Start from the stick and choose **Install an LFMconnect radio node**. **This erases the computer.**
4. When the computer restarts, remove the stick.
5. Ask the radio node admin to check that the node is **Online**.

Erase the stick afterwards.

### Debian 13 or Raspberry Pi OS (64-bit) already installed

Copy the code and the package to the computer. Choose `arm64` for a Raspberry Pi and `amd64` for an ordinary computer:

```sh
sudo install -D -m 0600 lfmconnect-enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb
```

The node deletes the code when it has used it.

## Check the node

![The radio nodes table](images/radio-nodes.png)

Under **Management**, choose **Refresh** and look at **State**:

| State | Meaning |
| --- | --- |
| Waiting for enrolment | The code has not been used yet |
| Online | The node is connected |
| Offline | The node was connected before, but is not now |

Then test it with a dispatcher:

1. The radio should show **ready** in its talkgroup panel.
2. Talk to the talkgroup. The radio should show **transmitting**, and stop when you release.
3. If the simulated radio is set to play calls back, you hear your own words. Installed nodes start with this setting on.
4. Change the channel and check that the list shows the new one.

## Replace a node

Use this when a node is broken, lost or stolen. The radio keeps its name, talkgroup and rights.

1. Under **Management**, find the radio and choose **Replace node**.
2. Choose the button again when it asks **Disconnect the current node?**
3. Save the new code and install the new computer with it.

The old node is cut off at once. If a node is stolen, do steps 1 and 2 immediately, even without a new computer.

## Look after the nodes

| Task | How, on the node itself |
| --- | --- |
| Follow the log | `sudo journalctl -fu lfm-node` |
| Change settings | Edit `/etc/lfmconnect/node.env`, then `sudo systemctl restart lfm-node` |
| Update | Install the newer package in the same way as the first |

The USB installer does not install SSH, so these need a screen and keyboard at the site. Debian installs its own security updates. The radio node program does not update itself yet.

**Note the date when you enrol each node.** Its certificate lasts two years, and the test version cannot renew it. Replace the certificate before then, with **Replace node** and a new code.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The node stays at "Waiting for enrolment" | Check the network cable and internet connection, then the log. If the code has expired, make a new one |
| The node is offline | Ask the site to check power and network. The node reconnects by itself |
| "Radio interface missing" | The node cannot find its radio card. Check that it is connected |
| Every node is offline | Contact the control node admin |
| The computer does not start from the stick | Turn off Secure Boot in the BIOS settings and try again |

## Safety and permission on the air

- A radio that is controlled remotely can transmit at any time. Nobody should touch the antenna while the radio is on.
- Check that your licence allows remote use. For RHA68 in Finland, this is possible under a fixed base station licence from Traficom. Each organisation must check its own licence.
- To stop a radio at once, turn off its power at the site.

## Planned: real radios

- **Radio cards.** The radio will always be connected through a separate radio interface card: a USB card or an add-on board for the Raspberry Pi. The first radio is the Motorola CM360, with up to 7 channels.
- **Profiles.** You will choose a ready-made profile for the card and the radio. LFMconnect does not program the radio itself.
- **On-air test.** After installation, you will test the radio with the volunteer at the site on the phone.
- **Easier installation.** The plan is a ready-made image for each type of computer, with updates that install themselves and go back if they fail.
- **Two or more control nodes.** The radio node will switch to another control node if the first one fails.
