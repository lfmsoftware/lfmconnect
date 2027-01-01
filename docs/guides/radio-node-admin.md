**English** | [Suomi](../fi/guides/radio-node-admin.md)

# LFMconnect: radio node admin guide

Version 0.20 · 1 January 2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A radio node is a small computer next to one or more radios. It connects them to LFMconnect over the internet. As a radio node admin you add radio nodes and radios, help get them installed, and replace them when they break.

**About this version.** LFMconnect supports two real radio interface cards, the **Repeater Builder RIM-Lite** and the **Repeater Builder RIM-Maxtrac**. **No real card or radio has been tried yet**, only simulated cards. The ready-made images have been tried only in virtual machines, and the first moments of a Raspberry Pi, before Linux starts, not even there. The Raspberry Pi Zero 2 W and Wi-Fi have been tried only in an emulator, not with a real Zero 2 W or a real Wi-Fi network. In the test version, only the first cluster manager has the radio node admin's rights.

**Which release.** The guide describes the first release after 0.15.2. Releases 0.14.0 to 0.15.2 do not have the [RIM-Maxtrac card](#a-card-that-can-change-channel). Releases 0.13.0 and 0.13.1 also do not go on to [another control node](#several-control-nodes). Releases 0.11.0 and 0.12.0 also do not have the limit of 20 minutes for [all transmissions together](#how-a-radio-node-works). Releases 0.8.0 to 0.10.0 also do not have Wi-Fi or support for the Raspberry Pi Zero 2 W. Otherwise they work in the same way. Releases 0.5.1 to 0.7.2 send the radios' speech only over TCP and do not show [**Connected without UDP**](#check-the-connection) either. Release 0.5.0 and older ones do not have the [radio's details](#write-down-the-radios-details). Release 0.3.0 has the radio cards, but not the ready-made images, the updates by themselves or the talk time limit. Install its nodes [on Debian](#debian-13-or-raspberry-pi-os-64-bit-already-installed). Release 0.2.0 and older ones have only a simulated radio, and each node has exactly one. If you update from them, read [Update from release 0.2.0 or older](#update-from-release-020-or-older) first.

## How a radio node works

- The node contacts the control node by itself. It works behind a home router, a mobile connection or a provider's shared address (CGNAT). You do not open or forward any ports there. See [Check the connection](#check-the-connection).
- One node can run several radios. Each radio has its own **interface card**, which joins the radio to the computer.
- Each radio belongs to one talkgroup. It takes its network type, such as RHA68, from the talkgroup.
- A radio transmits only while the node has a working connection. If the connection breaks, it stops within about a second.
- The control node ends each call at the [talk time limit](#set-the-talk-time-limit). The node itself ends any transmission after 2 minutes at the latest.
- The node also counts all the time that a radio transmits. Time off the air takes the same time away again, so ordinary traffic never reaches the limit. At 20 minutes, the node stops the transmission, and the radio cannot transmit for a minute.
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

Each release from 0.4.0 on has two ready-made images on the [releases page](https://github.com/lfmsoftware/lfmconnect/releases).

| File | For |
| --- | --- |
| `lfmconnect-node-pc_VERSION.img.xz` | A USB stick that installs small computers with an x86-64 processor and UEFI, such as the Dell Wyse 3040 and 5070 and the Fujitsu Futro S740. The disk needs at least 8 GB |
| `lfmconnect-node-rpi_VERSION.img.xz` | A memory card of at least 8 GB for the Raspberry Pi 4, 5 or [Zero 2 W](#raspberry-pi-zero-2-w) |

A node installed from an image [updates itself](#updates).

### Write the image

You can do this on Windows, Mac or Linux.

1. Install [Raspberry Pi Imager](https://www.raspberrypi.com/software/). It writes both images. Do not unpack the file.
2. Choose **Use custom** as the operating system, and then the image file. Choose the stick or the card. **Everything on it is erased.** If Imager offers to change settings, answer **No**.
3. Take the stick or card out and put it back in. A small drive named **LFMCONNECT** appears. If Windows wants to format another part, answer **Cancel**.
4. Copy the enrolment code `lfmconnect-enrol.txt` to the drive LFMCONNECT.
5. If a Raspberry Pi will use Wi-Fi, [fill in the Wi-Fi settings](#use-wi-fi-on-a-raspberry-pi) on the same drive.
6. Eject the drive.

Keep the stick or card as safe as the code until it has been used. The node deletes the code when it has taken it over. You can use a USB stick again for the next node, with a new code.

### Use Wi-Fi on a Raspberry Pi

**A cable is more reliable than Wi-Fi,** so use one where you can. Otherwise:

1. Open the file `lfmconnect-wifi.txt` on the drive LFMCONNECT in a text editor, such as Notepad.
2. Fill in the three lines and save the file. `country` is the two-letter code of the country where the node is:

```
name=My network
password=the password of the network
country=FI
```

- The node joins networks with a WPA2 password, also when they allow both WPA2 and WPA3.
- It cannot join open networks, networks that allow only WPA3, or networks that ask for a user name or show a sign-in page.
- When the cable and the Wi-Fi both work, the node uses the cable.

The node deletes the file when it has taken the settings over. To change them later, put the card in a computer, write a new `lfmconnect-wifi.txt` with the same three lines on the drive LFMCONNECT, and start the node with the card again.

### Raspberry Pi Zero 2 W

It is small and cheap, and suits a test node or an indoor site with good Wi-Fi. **Choose a Raspberry Pi 4 or 5 for a node that others depend on.** The older Zero and Zero W do not work.

- It joins only **2.4 GHz** Wi-Fi networks.
- Connect the interface card to the micro-USB socket marked **USB**, with an adapter from micro-USB (OTG) to an ordinary USB socket. The other socket, **PWR IN**, is for the power supply.
- To use a network cable, connect a USB hub with an Ethernet port, and the interface card to the same hub.
- Keep the end of the board that has its antenna away from metal and from the radio's antenna.

### Start a Raspberry Pi

Put the card in, connect the network cable if you use one, and then the power. The network must give addresses automatically (DHCP). The node should be **Online** after a few minutes. A screen shows how it is doing, but you do not need one.

**If a Raspberry Pi 4 does not start**, the start program on its board may be older than 25 November 2022. Update it once: in Raspberry Pi Imager, choose **Misc utility images**, **Bootloader**, **SD Card Boot**, and write that to another card. Start the Pi with it and wait until the green light blinks evenly. Then put the radio node's card back.

### Install a small computer

1. Connect a screen, a keyboard and the network cable, and put the stick in.
2. In the computer's settings, make it turn on by itself when power returns. On a Dell, press F2 at the start and set *AC Recovery* to *Power On*.
3. Start from the stick. On a Dell, press F12 and choose the stick. Secure Boot can stay on.
4. The screen names the disk that will be erased. Check it, type `ERASE` and press Enter. **This erases the computer.** Anything else changes nothing.
5. When the screen says that it is ready, press Enter. Wait until the computer is off, take the stick out and turn the computer on.

The node should be **Online** after a minute or two. It no longer needs the screen and keyboard.

### Debian 13 or Raspberry Pi OS (64-bit) already installed

You can also install only the program, but **such a node does not update itself**. Copy the code and the package to the computer. Choose `arm64` for a Raspberry Pi and `amd64` for an ordinary computer:

```sh
sudo install -D -m 0600 lfmconnect-enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb
```

## Check the node

Under **Management**, choose **Refresh** and find the node:

| State | Meaning |
| --- | --- |
| Waiting for enrolment | The code has not been used yet |
| Online | The node is connected |
| Offline | The node was connected before, but is not now |

The page also shows the node's computer, version and the interface cards that no radio uses.

## Add a radio

**Have you never connected this kind of card or radio before?** Then follow [First test with a real radio](https://github.com/lfmsoftware/lfmconnect/blob/main/docs/first-radio-test.md) with the person at the site. It explains the cable, tests the card alone, and transmits into a dummy load first.

The talkgroup must exist, and the node must be online. Connect the card to the node and choose **Refresh**.

1. Choose **Add a radio** on the node.
2. Type a name for the radio, and choose its talkgroup. The test version cannot change them later, so check both.
3. Choose the **Interface card** and its **Kind**.
4. Leave the other settings as they are for now. **Keep the transmit level at 10 %** until you have tested it.
5. Choose **Add radio**.

![The form for adding a radio](images/add-radio.png)

*This node uses a simulated card, which is good for practice.*

If the card says **by its USB port**, the node knows it only by the port. Keep it in the same port, or choose it again after a move.

### A card that can change channel

With most cards, somebody at the site changes the radio's channel by hand. The **Repeater Builder RIM-Maxtrac** can do it from LFMconnect, for up to 4 channels. It plugs straight into the accessory connector of many Motorola mobile radios. **It has never been tried with a real card or radio.**

1. **Update first.** Ask the control node admin to make a backup and to update every control node. The radio node must have the same release too. Older releases do not know this card, and **the control node cannot go back to one** after you have chosen it.
2. **Have the radio programmed for it.** The technical manual shows [which pin does what](https://github.com/lfmsoftware/lfmconnect/blob/main/docs/manual/technical-manual.md#changing-channel-with-the-rim-maxtrac). LFMconnect does not program the radio. On the Motorola CM360, turn off the emergency function of pin 9, because this card may start it.
3. Choose the kind **Repeater Builder RIM-Maxtrac** for the radio.
4. **Turn the radio's own channel selector to channel 4 and leave it there.** If somebody turns it, channel 4 in LFMconnect becomes another channel, and the page cannot see it. A label on the radio helps.
5. Write down channels 1 to 4 under [**Details**](#write-down-the-radios-details), with the same numbers as in the radio.
6. **Do the checks in the same part of the manual** with a dummy load, before the radio gets an antenna.

The node remembers the channel when it restarts. While its program is stopped or the card has no power, the radio may be on another channel than the page says.

### Check the connection

The radio's row in **Management** shows how its speech travels:

| State | Meaning |
| --- | --- |
| Connected | Speech goes over UDP. This is the best way |
| Connected without UDP | The radio works, but its speech goes over TCP and breaks up more easily on a poor connection |
| Not connected | The radio cannot be used now |

If the site's network limits outgoing traffic, ask its owner to allow these to every control node of the cluster:

| Outgoing port | Needed for |
| --- | --- |
| TCP 8444 | Everything. The node does not work without it |
| UDP 8443 | The best sound |

**Connected without UDP** also shows when the node has release 0.7.2 or older. Check its version before you look for a fault in the network.

This has been tested behind a simulated router, not yet on a real mobile or satellite connection.

### Several control nodes

If the cluster has several control nodes, a radio node gets a list of them all. When it loses the one that it uses, it goes on to the next one by itself, with all its radios.

- **It first stops transmitting.** A call that is going on ends.
- **It stays on the new one** until that one fails too.
- **Management shows where it is,** for example **Online, connected to cn2.lfmconnect.example.com**. Readings, the test transmission and **Save a report** work only on that control node. Open its web address to use them. Settings are changed only on the main control node.
- **The node needs release 0.14.0 or newer.** Nodes that were installed from an image update themselves. Update the others by hand.

This has been tested on one computer, not yet with real radios or servers.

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

### Write down the radio's details

Choose **Details** beside the radio and write down how it has been programmed. Dispatchers then see the names and frequency of its channel. **This does not program the radio** or change its frequency or power, so copy the values from the radio's own programming.

![The details of the radio Hilltop](images/radio-details.png)

*This card can change channel. The names and powers are examples.*

1. Type the **type of radio**, and choose how it can change channel.
2. Add the channels. For an RHA68 radio, choose them from **Add an RHA68 channel**, which fills in the official name, such as RHA CH12, and the frequency. For others, choose **Add a channel**.
3. Check each channel:

| Field | What to write |
| --- | --- |
| Number | The channel's number in the radio. A card that can change channel uses it to choose the channel, so it must be right |
| Official name | The channel's name everywhere, such as RHA CH12 |
| Tactical name, if any | What this radio's users call the channel for now, such as SAR OPS 1. It belongs to this radio only. Dispatchers see both names: SAR OPS 1 (RHA CH12) |
| Receive and transmit | The frequencies in MHz. Leave **Transmit** empty if it is the same |
| Modulation, power and CTCSS | As programmed in the radio. Only managers see them |
| Only for listening, never transmits | Tick it if nobody may transmit on the channel. The control node then does not key the radio there |

4. If the card cannot change channel, as with the RIM-Lite, choose **The radio is now on channel**. The page cannot see what is set on the radio, so correct this each time somebody turns its knob.
5. Choose **Save**. The radio stays connected.

- **Once there is a list, dispatchers can choose only its channels.** List every channel that they need.
- **"Only for listening" is only as right as your list.** If the radio is on another channel than the page says, it may transmit there. If nobody may ever transmit on a channel, block transmitting in the radio's own programming too.
- **The list of RHA68 channels** comes from Traficom regulation 15 AW/2026 M, section 11.3. Check there who may use a channel, where and with what power.
- **Ask the control node admin for a backup before you save details for the first time.** After that, the control node cannot go back to release 0.5.0 or older.

### Set the talk time limit

Each call has a time limit, so that a stuck button cannot keep a radio on the air. The cluster manager sets it for the talkgroup, 1 minute at first. You can give a radio a shorter one, for example if it gets hot in long transmissions.

1. Under **Management**, find the radio in its node's table.
2. Choose the time under **Talk time limit**. **As the talkgroup** means that the radio has no limit of its own.

**Change it when nobody talks,** because the radio starts again and any transmission ends. The smallest limit counts for the whole talkgroup, so tell the cluster manager and the dispatchers.

The node's own timer then stops the transmitter 2 seconds after the radio's own limit at the latest, even if the control node does not.

**A radio that receives for longer than the limit is muted** until its channel is quiet, and its panel says **PTT timeout**. If it happens often, look for a stuck button or a disturbance on the channel, or check the squelch.

### Practise without a card

This works only on a node where you installed the program on Debian or Raspberry Pi OS yourself. There, set `LFM_OPTIONS=-sim-parrot` in `/etc/lfmconnect/node.env` and restart the node. It then offers one simulated card and does not use real ones. The simulated radio plays every call back, so you hear your own words. It has 7 channels, so you can also practise changing them and writing down their details. Empty the setting and restart to use real cards again.

## Remove a radio or a node

![The node Hilltop with one radio](images/radio-nodes.png)

- **Remove** takes a radio away. The rights that were given for that radio alone go too.
- **Remove node** takes the node away. It appears when the node has no radios.

Both ask you to choose the button again.

## Replace a node

Use this when a node is broken, lost or stolen. The radios keep their names, talkgroups, settings and rights.

1. Under **Management**, find the node and choose **Replace node**.
2. Choose the button again when it asks **Disconnect the current node?**
3. Save the new code and install the new computer with it. If you keep a computer that was installed from an image, copy the code to a USB stick instead, put it in and restart the computer.
4. Connect the cards and look at **Interface card**. If it says **Card not found**, choose **Set up** and choose the card again.

The old node is cut off at once. If a node is stolen, do steps 1 and 2 immediately, even without a new computer.

## Look after the nodes

### Updates

A node that was installed from an image gets new versions from the control node. **You do nothing**, and Debian's security fixes come the same way.

1. When the control node has been updated, it offers the new version to its nodes, one node at a time.
2. The node downloads and installs it while the radios work as usual.
3. When every radio has been quiet for 10 minutes, the node restarts. Its radios are away for a minute or two.
4. If the new version does not reach the control node within 15 minutes, the node goes back to the previous one by itself.

The node's panel in **Management** shows how it goes, for example "is installed and starts when all radios have been quiet for 10 minutes". If it says "did not work, so this is the previous version again", the node still works. The other nodes then do not get that version, and the node tries it again after a day. Save a report and tell the project.

The other nodes also wait if a node does not come back after its restart, or if its radio is never quiet for 10 minutes. If a node stays away, ask the site to turn its power off and on. If that does not help, use [Replace node](#replace-a-node), and ask the control node admin to restart the control node so that the others can continue.

The node accepts only versions that are signed with the project's key.

### Find a fault

An image node lets nobody in over the network, and nobody can sign in at its keyboard. Its screen shows whether the network and the control node are reached. If you need to sign in:

1. Make a text file `admin-password.txt` with a password of at least 12 characters on one line. Copy it to a USB stick.
2. Put the stick in the node, and turn the power off and on. The node deletes the file.
3. Press Alt+F2 and sign in as `lfmadmin`.

| Task | How, on the node itself |
| --- | --- |
| Follow the log | `sudo journalctl -fu lfm-node`. On an image node, the log is lost at a restart |
| List the interface cards | `lfm-node -cards`. This cannot transmit |
| Change settings, only without an image | Edit `/etc/lfmconnect/node.env`, then `sudo systemctl restart lfm-node` |
| Update, only without an image | Install the newer package in the same way as the first |

**Save a report** on the Management page makes a text file about the node, its cards and recent readings. It has no names, addresses, keys or serial numbers. Read it before you send it to somebody who helps you.

**Note the date when you enrol each node.** Its certificate lasts two years, and the test version cannot renew it. Replace the certificate before then, with **Replace node** and a new code.

### Update from release 0.2.0 or older

1. Ask the control node admin to back up and update the control node first. **They cannot go back to 0.2.0 or older without the backup.**
2. Nodes that you have not updated keep working as before.
3. Update the node with the new package. To get a node that updates itself, install it again from an image with **Replace node** instead. Either way, its radio keeps its name, talkgroup and rights, but **it cannot transmit until you choose an interface card for it** with **Set up**.
4. An updated node no longer starts with a simulated radio. See [Practise without a card](#practise-without-a-card) if you want it.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The node stays at "Waiting for enrolment" | Check the network cable and internet connection. A screen connected to an image node tells what is wrong. If the code has expired, make a new one |
| A Raspberry Pi does not join the Wi-Fi network | Its screen says "No connection to the Wi-Fi network". Check that the network is of a [kind that works](#use-wi-fi-on-a-raspberry-pi), and with a Zero 2 W that it is a 2.4 GHz one. Then write a new `lfmconnect-wifi.txt` with the right name and password on the card, or use a cable |
| The node is offline | Ask the site to check power and network. The node reconnects by itself |
| "Radio interface missing" in the talkgroup panel, or **Card not found** | Check the USB cable, and that the card is in the same port as before. If it was moved, choose it again under **Set up** |
| No interface card to choose | Connect the card and choose **Refresh**. `lfm-node -cards` on the node shows the cards and why one cannot be used |
| **Not set up** beside a radio | Choose **Set up** and an interface card |
| "The radio is in use, or its interface card is missing" | Wait until nobody talks. If it does not help, check the card and the squelch setting |
| "The radio is on a channel that is only for listening" | Change the channel, or correct it under **Details** |
| "Not possible: that channel is not in the radio's channel list" | Add the channel under **Details** |
| "PTT timeout" in the talkgroup panel | The radio has received for too long. See [Set the talk time limit](#set-the-talk-time-limit) |
| The radio transmits when it should not | Turn off its power at once, and tell the project what happened |
| **Connected without UDP** beside a radio | See [Check the connection](#check-the-connection). If all radios show it, contact the control node admin |
| Every node is offline | Contact the control node admin |
| "The radio node is connected to" another control node | Open the management page there for readings and tests. See [Several control nodes](#several-control-nodes) |
| The computer does not start from the stick | Check that it is set to start with UEFI, and choose the stick in its start menu. Write the stick again if it does not help |
| "There was no enrolment code on the USB stick" | Copy the code to a USB stick, put it in the computer and turn it on |
| The Raspberry Pi 4 does not start | See [Start a Raspberry Pi](#start-a-raspberry-pi) |

## Safety and permission on the air

- A radio that is controlled remotely can transmit at any time. Nobody should touch the antenna while the radio is on.
- **Do not leave a radio on alone** until you have tested that the card releases it when the program stops. Step 7 of the first test shows how.
- Set the radio's own time-out timer, if it has one. It works even if everything else fails.
- Check that your licence allows remote use. For RHA68 in Finland, this is possible under a fixed base station licence from Traficom. Each organisation must check its own licence.
- To stop a radio at once, turn off its power at the site.

## Planned

- **More cards.** Other USB cards, and add-on boards for the Raspberry Pi.
- **Changing channels on a real radio.** The first radio is the Motorola CM360, with up to 4 channels. The [RIM-Maxtrac](#a-card-that-can-change-channel) still has to be tried with it.
