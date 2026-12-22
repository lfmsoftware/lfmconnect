# LFMconnect: radio node admin guide

Version 0.4 · 22 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A radio node is a small computer next to one or more radios. It connects them to LFMconnect over the internet. As a radio node admin you add radio nodes and radios, help get them installed, and replace them when they break.

**About this version.** LFMconnect now supports a first real radio interface card, the **Repeater Builder RIM-Lite**. **No real card or radio has been tried yet**, only a simulated card. The installation has been tested in a virtual machine, but not yet on a real Wyse 3040 or Raspberry Pi, or from a real USB stick. In the test version, only the first cluster manager has the radio node admin's rights.

**Which release.** The guide describes the release that comes after 0.2.0. Release 0.2.0 and older ones have only a simulated radio, and each node has exactly one. If you update from them, read [Update from release 0.2.0 or older](#update-from-release-020-or-older) first.

## How a radio node works

- The node contacts the control node by itself. The site needs only an ordinary internet connection, with no open ports.
- One node can run several radios. Each radio has its own **interface card**, which joins the radio to the computer.
- Each radio belongs to one talkgroup. It takes its network type, such as RHA68, from the talkgroup.
- A radio transmits only while the node has a working connection. If the connection breaks, it stops within about a second.
- The node ends any transmission after 2 minutes.
- Until you have added a radio to it, a node cannot transmit.

## Add a radio node

1. Sign in and choose **Management**.
2. Find **Add a radio node**. Type a name that tells where the node is, for example `Hilltop`. The test version cannot change it later.
3. Choose **Add and make a code**.
4. Choose **Save as a file** to save the enrolment code.

![An example of an enrolment code](images/enrolment-code.png)

*This code is only an example, from a test cluster that no longer exists. The QR code holds the same text.*

The code works once, for 7 days. Until it is used, anyone who has it could connect their own computer as this node, so send it privately. If it expires or gets into the wrong hands, choose **New code**. The old code then stops working.

## Install the node

There are two ways. Both need the radio node package, `lfm-node_VERSION_amd64.deb` or `lfm-node_VERSION_arm64.deb`, from the [releases page](https://github.com/khuopio/lfmconnect/releases). While the project is private, you must be signed in to GitHub with access to it.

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

Under **Management**, choose **Refresh** and find the node:

| State | Meaning |
| --- | --- |
| Waiting for enrolment | The code has not been used yet |
| Online | The node is connected |
| Offline | The node was connected before, but is not now |

The page also shows the node's computer, version and the interface cards that no radio uses.

## Add a radio

**Have you never connected this kind of card or radio before?** Then follow [First test with a real radio](https://github.com/khuopio/lfmconnect/blob/main/docs/first-radio-test.md) with the person at the site. It explains the cable, tests the card alone, and transmits into a dummy load first.

The talkgroup must exist, and the node must be online. Connect the card to the node and choose **Refresh**.

1. Choose **Add a radio** on the node.
2. Type a name for the radio, and choose its talkgroup. The test version cannot change them later, so check both.
3. Choose the **Interface card** and its **Kind**.
4. Leave the other settings as they are for now. **Keep the transmit level at 10 %** until you have tested it.
5. Choose **Add radio**.

![The form for adding a radio](images/add-radio.png)

*This node uses a simulated card, which is good for practice.*

If the card says **by its USB port**, the node knows it only by the port. Keep it in the same port, or choose it again after a move.

## Set the levels

After you add a radio, the page shows it live. You can return there with **Set up**. Choose **Save** after each change to try it.

![The settings of a radio during a test transmission](images/radio-setup.png)

*The radio is sending the test tone.*

| Setting | How to set it |
| --- | --- |
| Receive level | Normal speech should peak at about −12 dB |
| Boost a weak receive signal | Only if the receive level is at its highest and the sound is still weak |
| Transmit level | Start at 10 %. Raise it in small steps and make a test transmission after each one |
| While the radio receives, its squelch line is | Choose the other value if the page says **Squelch open** in silence and **Squelch closed** during a call |
| The radio can receive while it transmits, like a repeater | Leave it off for an ordinary radio |

**Test transmission** sends a tone for 5 seconds. Choose the button again when it asks. **The radio really transmits**, so follow [the safety rules](#safety-and-permission-on-the-air), and make sure that somebody is beside the radio the first time. The test is refused while the radio is in use.

Then test it with a dispatcher:

1. The radio should show **ready** in its talkgroup panel.
2. Talk to the talkgroup. The radio should show **transmitting**, and stop when you release.
3. Let somebody call on another radio. The panel should show **receiving**, and you should hear the call.

With the RIM-Lite, the radio stays on the channel that was set on it by hand.

### Practise without a card

On the node, set `LFM_OPTIONS=-sim-parrot` in `/etc/lfmconnect/node.env` and restart the node. It then offers one simulated card and does not use real ones. The simulated radio plays every call back, so you hear your own words. It has 7 channels, so you can also practise changing them. Empty the setting and restart to use real cards again.

## Remove a radio or a node

![The node Hilltop with one radio](images/radio-nodes.png)

- **Remove** takes a radio away. The rights that were given for that radio alone go too.
- **Remove node** takes the node away. It appears when the node has no radios.

Both ask you to choose the button again.

## Replace a node

Use this when a node is broken, lost or stolen. The radios keep their names, talkgroups, settings and rights.

1. Under **Management**, find the node and choose **Replace node**.
2. Choose the button again when it asks **Disconnect the current node?**
3. Save the new code and install the new computer with it.
4. Connect the cards and look at **Interface card**. If it says **Card not found**, choose **Set up** and choose the card again.

The old node is cut off at once. If a node is stolen, do steps 1 and 2 immediately, even without a new computer.

## Look after the nodes

| Task | How, on the node itself |
| --- | --- |
| Follow the log | `sudo journalctl -fu lfm-node` |
| Change settings | Edit `/etc/lfmconnect/node.env`, then `sudo systemctl restart lfm-node` |
| List the interface cards | `lfm-node -cards`. This cannot transmit |
| Update | Install the newer package in the same way as the first |

The USB installer does not install SSH, so these need a screen and keyboard at the site. Debian installs its own security updates. The radio node program does not update itself yet.

**Save a report** on the Management page makes a text file about the node, its cards and recent readings. It has no names, addresses, keys or serial numbers. Read it before you send it to somebody who helps you.

**Note the date when you enrol each node.** Its certificate lasts two years, and the test version cannot renew it. Replace the certificate before then, with **Replace node** and a new code.

### Update from release 0.2.0 or older

1. Ask the control node admin to back up and update the control node first. **They cannot go back to 0.2.0 or older without the backup.**
2. Nodes that you have not updated keep working as before.
3. Update the node. Its radio keeps its name, talkgroup and rights, but **it cannot transmit until you choose an interface card for it** with **Set up**.
4. An updated node no longer starts with a simulated radio. See [Practise without a card](#practise-without-a-card) if you want it.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The node stays at "Waiting for enrolment" | Check the network cable and internet connection, then the log. If the code has expired, make a new one |
| The node is offline | Ask the site to check power and network. The node reconnects by itself |
| "Radio interface missing" in the talkgroup panel, or **Card not found** | Check the USB cable, and that the card is in the same port as before. If it was moved, choose it again under **Set up** |
| No interface card to choose | Connect the card and choose **Refresh**. `lfm-node -cards` on the node shows the cards and why one cannot be used |
| **Not set up** beside a radio | Choose **Set up** and an interface card |
| "The radio is in use, or its interface card is missing" | Wait until nobody talks. If it does not help, check the card and the squelch setting |
| The radio transmits when it should not | Turn off its power at once, and tell the project what happened |
| Every node is offline | Contact the control node admin |
| The computer does not start from the stick | Turn off Secure Boot in the BIOS settings and try again |

## Safety and permission on the air

- A radio that is controlled remotely can transmit at any time. Nobody should touch the antenna while the radio is on.
- **Do not leave a radio on alone** until you have tested that the card releases it when the program stops. Step 7 of the first test shows how.
- Set the radio's own time-out timer, if it has one. It works even if everything else fails.
- Check that your licence allows remote use. For RHA68 in Finland, this is possible under a fixed base station licence from Traficom. Each organisation must check its own licence.
- To stop a radio at once, turn off its power at the site.

## Planned

- **More cards.** Other USB cards, and add-on boards for the Raspberry Pi.
- **Changing channels.** The first radio is the Motorola CM360, with up to 7 channels. The RIM-Lite has no lines for this, so it needs another card. LFMconnect does not program the radio itself.
- **Easier installation.** The plan is a ready-made image for each type of computer, with updates that install themselves and go back if they fail.
- **Two or more control nodes.** The radio node will switch to another control node if the first one fails.
